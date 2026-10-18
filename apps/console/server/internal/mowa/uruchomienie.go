// Odpowiedzialność pliku: przeprowadzenie pomocnika transkrypcji przez
// jedyną dozwoloną drogę startu procesu i zebranie tego, co powiedział.
package mowa

import (
	"context"
	"errors"
	"io"
	"sync"
	"time"

	"danacoconsole/server/internal/session"
	"danacoconsole/server/internal/zewnetrzne"
)

// Wynik niesie surowy rezultat jednego uruchomienia pomocnika; dwa
// strumienie oddzielnie, a nie sklejone w jeden napis dla Operatora.
type Wynik struct {
	// Wyjscie — bajty ze standardowego wyjścia pomocnika.
	Wyjscie []byte
	// Diagnostyka — tekst z wyjścia diagnostycznego pomocnika.
	Diagnostyka string
}

// Uruchom przeprowadza pomocnika przez port session.Uruchamiacz; limit
// czasu jest obowiązkowy, bo pomocnik bez granicy nie kończy się nigdy.
func Uruchom(ctx context.Context, u session.Uruchamiacz, okno session.Okno,
	zasady session.Zasady, obszar session.Obszar,
	p Pomocnik, argumenty []string, katalog string, limit time.Duration) (Wynik, error) {

	if p.Nexus != "" && p.Skrypt != "" && limit > 0 {
		narzedzie := zewnetrzne.Narzedzie{
			Nazwa: "pomocnik transkrypcji (Python)", Program: p.Program, Nexus: p.Nexus,
		}
		wynik, obsluzono, err := zewnetrzne.WolajPrzezTor(ctx, okno, zasady, obszar,
			narzedzie, argumenty, katalog, limit)
		if obsluzono {
			return Wynik{Wyjscie: wynik.Wyjscie, Diagnostyka: wynik.Diagnostyka}, err
		}
	}
	if u == nil {
		return Wynik{}, errors.New("silnik mowy: serwer nie ma uruchamiacza procesów" +
			" — pomocnik transkrypcji nie ma czym wystartować;" +
			" naprawa: podpiąć warstwę kanału (injection) przy składaniu serwera")
	}
	if p.Program == "" || p.Skrypt == "" {
		return Wynik{}, &BrakPomocnika{Powod: errors.New(
			"para interpreter+skrypt niekompletna w chwili uruchomienia")}
	}
	if limit <= 0 {
		return Wynik{}, errors.New("silnik mowy: uruchomienie bez granicy czasu odrzucone" +
			" — transkrypcja bez granicy wisiałaby bez końca;" +
			" naprawa: podać dodatnią granicę czasu przy wywołaniu")
	}

	polecenie := session.Polecenie{
		Program:   p.Program,
		Argumenty: argumenty,
		Katalog:   katalog,
		// Pomocnik potrzebuje środowiska systemu, żeby interpreter odnalazł
		// własne biblioteki.
		DziedziczSrodowisko: true,
	}
	dopuszczone, err := session.SprawdzPolecenie(zasady, obszar, polecenie)
	if err != nil {
		return Wynik{}, err
	}

	uchwyt, err := u.UruchomProces(ctx, okno, dopuszczone)
	if err != nil {
		return Wynik{}, errors.New("silnik mowy: nie można uruchomić pomocnika " +
			p.Program + " w " + dopuszczone.Katalog + ": " + err.Error())
	}
	drzewo, err := session.PrzejmijDrzewo(uchwyt.Pid())
	if err != nil {
		// Proces już biegnie, a uchwytu drzewa nie ma — zostawienie go byłoby
		// sierotą.
		_ = uchwyt.Ubij()
		_ = uchwyt.Czekaj()
		return Wynik{}, errors.New("silnik mowy: nie można objąć drzewa procesu pomocnika: " + err.Error())
	}
	defer drzewo.Zwolnij()

	return zbierz(ctx, uchwyt, drzewo, limit)
}

// zbierz prowadzi uruchomiony proces do końca: pompuje oba strumienie,
// czeka z granicą czasu i ubija całe drzewo, gdy granica każe przerwać.
func zbierz(ctx context.Context, uchwyt session.UchwytProcesu, drzewo *session.DrzewoProcesu,
	limit time.Duration) (Wynik, error) {

	// Dokumentacja os/exec: Wait wolno wołać dopiero po zakończeniu odczytu
	// z potoków — równoległe Wait ucina końcówkę wyjścia (C-09). Dlatego jedna
	// gorutyna czyta oba strumienie do końca, a dopiero potem czeka na proces;
	// ubicie drzewa zamyka potoki i odblokowuje odczyt.
	type zebrane struct {
		wyjscie, diagnostyka []byte
		bladOdczytu          error
		bladZakonczenia      error
	}
	zakonczenie := make(chan zebrane, 1)
	go func() {
		var z zebrane
		var bladDiagnostyki error
		var wg sync.WaitGroup
		wg.Add(2)
		go func() { defer wg.Done(); z.wyjscie, z.bladOdczytu = czytajCalosc(uchwyt.Wyjscie()) }()
		go func() { defer wg.Done(); z.diagnostyka, bladDiagnostyki = czytajCalosc(uchwyt.Diagnostyka()) }()
		wg.Wait()
		if z.bladOdczytu == nil {
			z.bladOdczytu = bladDiagnostyki
		}
		z.bladZakonczenia = uchwyt.Czekaj()
		zakonczenie <- z
	}()

	zegar := time.NewTimer(limit)
	defer zegar.Stop()

	var powod string
	var z zebrane
	select {
	case z = <-zakonczenie:
	case <-zegar.C:
		powod = "przekroczona granica czasu " + limit.String()
		_ = drzewo.Ubij()
		z = <-zakonczenie
	case <-ctx.Done():
		powod = "żądanie przerwane przez serwer"
		_ = drzewo.Ubij()
		z = <-zakonczenie
	}

	wynik := Wynik{Wyjscie: z.wyjscie, Diagnostyka: string(z.diagnostyka)}
	bladZakonczenia := z.bladZakonczenia

	if powod != "" {
		// Wynik przerwany jest niepełny, więc nie idzie jako udany; diagnostyka
		// jedzie razem z odmową.
		return wynik, errors.New("silnik mowy: transkrypcja przerwana — " + powod +
			"; naprawa: podnieść granicę czasu albo podać krótsze nagranie")
	}
	if bladZakonczenia != nil {
		return wynik, errors.New("silnik mowy: pomocnik zakończył się niepowodzeniem: " +
			bladZakonczenia.Error())
	}
	if z.bladOdczytu != nil {
		return wynik, errors.New("silnik mowy: odczyt wyjścia procesu nie powiódł się: " + z.bladOdczytu.Error())
	}
	return wynik, nil
}

// czytajCalosc zbiera cały strumień procesu; wyjście pomocnika to jedna
// transkrypcja, więc idzie w całości do wyniku, nie przyrostowo.
func czytajCalosc(zrodlo io.Reader) ([]byte, error) {
	if zrodlo == nil {
		return nil, nil
	}
	return io.ReadAll(zrodlo)
}
