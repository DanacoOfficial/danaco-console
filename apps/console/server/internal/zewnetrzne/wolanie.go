// Pakiet zewnetrzne jest jedną drogą, którą rdzeń woła binaria arsenału; oddaje bajty i kod wyjścia, nie rozbiera wyjścia programu.
package zewnetrzne

import (
	"context"
	"errors"
	"io"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"danacoconsole/server/internal/session"
	"danacoconsole/shared"
)

// Nazwa jest nazwą dla Operatora i wchodzi do treści odmowy. Nexus jest nazwą polecenia w katalogu programów
// na danaco-nexus: gdy tor jest włączony, program z tym polem idzie na nexusa, a bez toru zostaje lokalny.
type Narzedzie struct {
	Nazwa   string
	Program string
	Pakiet  string
	Nexus   string
}

type Wynik struct {
	Wyjscie     []byte
	Diagnostyka string
}

// Przyczyna jest wypełniona, gdy brak wynika z toru programów (nexus niedostępny albo program poza przydziałem),
// i wtedy zastępuje treść o niepełnej instalacji serwera.
type BrakNarzedzia struct {
	Narzedzie Narzedzie
	Przyczyna error
}

func (b *BrakNarzedzia) Unwrap() error { return b.Przyczyna }

func (b *BrakNarzedzia) Error() string {
	if b.Przyczyna != nil {
		return b.Przyczyna.Error()
	}
	zdanie := "arsenał: nie ma na tej maszynie programu " + b.Narzedzie.Nazwa +
		" (" + b.Narzedzie.Program + "), a serwer tej czynności nie wykona bez niego"
	/* Odmowa nazywa brakujący pakiet, ale nie wydaje polecenia instalacji:
	   arsenał stoi po stronie serwera i jego niekompletność jest usterką
	   wdrożenia, nie zadaniem dla czytającego tę odmowę. Człon „naprawa"
	   otwiera zdanie o niepełnej instalacji tak samo jak w odmowach warstwy
	   modeli — czytający ma jedno miejsce, w którym szuka wyjścia. */
	if b.Narzedzie.Pakiet != "" {
		zdanie += "; naprawa: instalacja serwera jest niepełna — brakuje pakietu " + b.Narzedzie.Pakiet
	}
	return zdanie
}

func Stoi(n Narzedzie) bool {
	if t := aktywnyTor.Load(); t != nil && n.Nexus != "" {
		return t.stoi(context.Background(), n)
	}
	_, jest := Odnajdz(n)
	return jest
}

// Środowisko nie jest dziedziczone: binaria arsenału są samodzielne.
func Wolaj(ctx context.Context, u session.Uruchamiacz, okno session.Okno,
	zasady session.Zasady, obszar session.Obszar,
	n Narzedzie, argumenty []string, katalog string, limit time.Duration) (Wynik, error) {

	if wynik, obsluzono, err := WolajPrzezTor(ctx, okno, zasady, obszar, n, argumenty, katalog, limit); obsluzono {
		return wynik, err
	}
	if u == nil {
		return Wynik{}, errors.New("arsenał: serwer nie ma uruchamiacza procesów — " +
			"narzędzia zewnętrzne nie mają czym wystartować; " +
			"naprawa: podpiąć warstwę kanału (injection) przy składaniu serwera")
	}
	sciezka, jest := Odnajdz(n)
	if !jest {
		return Wynik{}, &BrakNarzedzia{Narzedzie: n}
	}
	if limit <= 0 {
		return Wynik{}, errors.New("arsenał: uruchomienie " + n.Nazwa +
			" bez granicy czasu odrzucone — przetwarzanie bez granicy wisiałoby bez końca; " +
			"naprawa: podać dodatnią granicę czasu przy wywołaniu")
	}

	polecenie := session.Polecenie{
		Program:   sciezka,
		Argumenty: argumenty,
		Katalog:   katalog,
	}
	dopuszczone, err := session.SprawdzPolecenie(zasady, obszar, polecenie)
	if err != nil {
		return Wynik{}, err
	}

	uchwyt, err := u.UruchomProces(ctx, okno, dopuszczone)
	if err != nil {
		return Wynik{}, errors.New("arsenał: nie można uruchomić " + n.Nazwa +
			" (" + n.Program + ") w " + dopuszczone.Katalog + ": " + err.Error())
	}
	drzewo, err := session.PrzejmijDrzewo(uchwyt.Pid())
	if err != nil {
		_ = uchwyt.Ubij()
		_ = uchwyt.Czekaj()
		return Wynik{}, errors.New("arsenał: nie można objąć drzewa procesu " +
			n.Nazwa + ": " + err.Error())
	}
	defer drzewo.Zwolnij()

	return zbierz(ctx, n, uchwyt, drzewo, limit)
}

// Okno zdalne Operatora zostaje przy dotychczasowej drodze: jego programy stoją na jego hoście, nie na nexusie.
func WolajPrzezTor(ctx context.Context, okno session.Okno, zasady session.Zasady, obszar session.Obszar,
	n Narzedzie, argumenty []string, katalog string, limit time.Duration) (Wynik, bool, error) {

	t := aktywnyTor.Load()
	if t == nil || n.Nexus == "" || okno.SrodowiskoWykonania == shared.ExecutionEnvRemote {
		return Wynik{}, false, nil
	}
	wynik, err := t.wolaj(ctx, zasady, obszar, n, argumenty, katalog, limit)
	return wynik, true, err
}

// Pompy ruszają przed czekaniem, inaczej bufor potoku zakleszcza proces.
func zbierz(ctx context.Context, n Narzedzie, uchwyt session.UchwytProcesu,
	drzewo *session.DrzewoProcesu, limit time.Duration) (Wynik, error) {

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
		// Wynik przerwany jest niepełny, więc nie wolno oddać go jako udanego.
		return wynik, errors.New("arsenał: " + n.Nazwa + " przerwany — " + powod +
			"; naprawa: podnieść granicę czasu albo podać mniejszy materiał")
	}
	if bladZakonczenia != nil {
		return wynik, errors.New("arsenał: " + n.Nazwa +
			" zakończył się niepowodzeniem: " + bladZakonczenia.Error() +
			opisDiagnostyki(wynik.Diagnostyka))
	}
	if z.bladOdczytu != nil {
		return wynik, errors.New("arsenał: odczyt wyjścia procesu nie powiódł się: " + z.bladOdczytu.Error())
	}
	return wynik, nil
}

func opisDiagnostyki(diagnostyka string) string {
	tresc := strings.TrimSpace(diagnostyka)
	if tresc == "" {
		return ""
	}
	tresc = przytnijDoBajtow(tresc, 400)
	return "; program powiedział: " + tresc
}

// przytnijDoBajtow ucina tekst do granicy w bajtach, cofając cięcie do początku
// znaku UTF-8 (polskie litery zajmują po dwa bajty), i dopisuje wielokropek,
// gdy coś odcięto.
func przytnijDoBajtow(tekst string, granica int) string {
	if len(tekst) <= granica {
		return tekst
	}
	for granica > 0 && !utf8.RuneStart(tekst[granica]) {
		granica--
	}
	return tekst[:granica] + "…"
}

func czytajCalosc(zrodlo io.Reader) ([]byte, error) {
	if zrodlo == nil {
		return nil, nil
	}
	return io.ReadAll(zrodlo)
}
