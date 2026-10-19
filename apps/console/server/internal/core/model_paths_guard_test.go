package core

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"danacoconsole/server/internal/konfig"
	"danacoconsole/server/internal/protocol"
	"danacoconsole/server/internal/session"
	"danacoconsole/shared"
)

// guardSciezekZapisujaca zapamiętuje wywołania, żeby sprawdzić, które żądania w ogóle docierają do mechanizmu guard.
type guardSciezekZapisujaca struct {
	okna     []string
	sciezki  []string
	odmowaNa string
}

func (s *guardSciezekZapisujaca) SprawdzOdczyt(_ context.Context, idOkna, sciezka string) error {
	s.okna = append(s.okna, idOkna)
	s.sciezki = append(s.sciezki, sciezka)
	if sciezka == s.odmowaNa {
		return protocol.JakoError(protocol.NowyBlad(shared.ErrorCodePermissionDenied, "poza obszarem okna"))
	}
	return nil
}

func zadanieZLadunkiem(komenda shared.MessageType, ladunek string) protocol.Request {
	return protocol.Request{Komenda: komenda, Ladunek: json.RawMessage(ladunek), Znana: true}
}

// TestGuardSciezekDotyczyTylkoModelu: ścieżki z żądania sprawdza się wyłącznie dla gniazda serwera narzędzi i komend z wykazu; Operator z okna interfejsu nie jest ograniczany.
func TestGuardSciezekDotyczyTylkoModelu(t *testing.T) {
	guard := &guardSciezekZapisujaca{odmowaNa: "/poza/obszarem.png"}
	r := (&Rdzen{}).ZeGuardSciezekModelu(guard)
	ctxModelu := kontekstModeluOkna("okno-modelu")

	blad := r.odmowaSciezki(ctxModelu, zadanieZLadunkiem(shared.CommandLibraryFileUpload,
		`{"sourcePath":"/poza/obszarem.png"}`))
	if blad == nil || blad.Code != shared.ErrorCodePermissionDenied {
		t.Fatalf("model wskazujący ścieżkę poza obszarem: %+v, oczekiwano permission_denied", blad)
	}
	if len(guard.okna) != 1 || guard.okna[0] != "okno-modelu" {
		t.Errorf("straż zapytano o okna %v, oczekiwano okna z tożsamości gniazda", guard.okna)
	}

	// Okno z tożsamości gniazda wygrywa z oknem wpisanym przez model w zasięgu żądania.
	guard.okna = nil
	zadanie := zadanieZLadunkiem(shared.CommandDesignAssetUpload, `{"sourcePath":"/ok.png"}`)
	zadanie.Zasieg.Okno = "okno-bez-izolacji"
	if blad := r.odmowaSciezki(ctxModelu, zadanie); blad != nil {
		t.Fatalf("ścieżka dozwolona odrzucona: %+v", blad)
	}
	if len(guard.okna) != 1 || guard.okna[0] != "okno-modelu" {
		t.Errorf("okno rozstrzygające %v, oczekiwano okna gniazda", guard.okna)
	}

	// Tablica ścieżek: jedna zła odrzuca całe żądanie.
	blad = r.odmowaSciezki(ctxModelu, zadanieZLadunkiem(shared.CommandStudioIngestQueueAdd,
		`{"windowId":"w","sourcePaths":["/ok.png","/poza/obszarem.png"]}`))
	if blad == nil {
		t.Error("tablica sourcePaths ze ścieżką spoza obszaru przeszła")
	}

	guard.sciezki = nil
	// Operator (gniazdo bez poświadczenia narzędzi), rdzeń i komenda spoza wykazu nie dochodzą do mechanizmu guard.
	for opis, tresc := range map[string]struct {
		ctx context.Context
		z   protocol.Request
	}{
		"operator":                  {context.Background(), zadanieZLadunkiem(shared.CommandLibraryFileUpload, `{"sourcePath":"/poza/obszarem.png"}`)},
		"komenda poza wykazem":      {ctxModelu, zadanieZLadunkiem(shared.CommandSessionCreate, `{"sourcePath":"/poza/obszarem.png"}`)},
		"archiwum (własna granica)": {ctxModelu, zadanieZLadunkiem(shared.CommandArchiveUnpack, `{"sourcePath":"/poza/obszarem.png"}`)},
	} {
		if blad := r.odmowaSciezki(tresc.ctx, tresc.z); blad != nil {
			t.Errorf("%s: odmowa %+v", opis, blad)
		}
	}
	if len(guard.sciezki) != 0 {
		t.Errorf("straż dostała ścieżki %v mimo wywołań spoza toru modelu", guard.sciezki)
	}
}

// TestKazdaKomendaZeSourcePathMaGuardAlboWlasnaGranice pilnuje wykazu względem kontraktu: nowa komenda z polem sourcePath musi trafić do wykazu albo być wprost wyłączona.
func TestKazdaKomendaZeSourcePathMaGuardAlboWlasnaGranice(t *testing.T) {
	wlasnaGranica := map[shared.MessageType]bool{
		shared.CommandArchivePack:   true,
		shared.CommandArchiveUnpack: true,
	}
	for _, komenda := range shared.NarzedziaModelu() {
		for _, parametr := range komenda.Parameters {
			if parametr.Name != "sourcePath" {
				continue
			}
			if _, jest := sciezkiOdczytuModelu[komenda.Command]; !jest && !wlasnaGranica[komenda.Command] {
				t.Errorf("komenda %s ma pole sourcePath, a nie ma jej w wykazie sciezkiOdczytuModelu", komenda.Command)
			}
		}
	}
}

// zbudujIzolacjeSciezek składa mechanizm guard z prawdziwym rozstrzygaczem: sesja, okno i katalog roboczy okna na dysku. Izolacja plików jest włączona tylko w oknie wskazanym przez wlaczona.
func zbudujIzolacjeSciezek(t *testing.T, wlaczona bool) (*izolacjaSciezekModelu, session.Okno, string) {
	t.Helper()
	zrodlo := konfig.NoweZrodloPamieciowe()
	rozstrzygacz := konfig.Nowy(zrodlo, nil)
	podstawa := t.TempDir()
	zrodlo.Ustaw(shared.ConfigScopeGlobal, "", KluczKatalogRoboczyPodstawa, podstawa, konfig.RodzajTekst)

	nadzorca := session.NowyNadzorca()
	sesja := nadzorca.Rejestr().ZalozSesje("izolacja ścieżek", "", 0)
	okno, err := nadzorca.Rejestr().OtworzOkno(sesja.Id, session.Ustawienia{Modul: "communication"})
	if err != nil {
		t.Fatalf("okno: %v", err)
	}
	if wlaczona {
		zrodlo.Ustaw(shared.ConfigScopeWindow, okno.Id, konfig.KluczIzolacjaPliki, konfig.IzolacjaWlaczona, konfig.RodzajTekst)
	}
	katalog := NowyKatalogRoboczy(rozstrzygacz)
	obszar := ObszarOkna(katalog.Ustal(konfig.Kontekst{Okno: okno.Id, KartaSesji: sesja.Id}, sesja.Id), okno.Id).KatalogRoboczy
	if obszar == "" {
		t.Fatal("okno nie ma katalogu roboczego")
	}
	return nowaIzolacjaSciezekModelu(rozstrzygacz, katalog, nadzorca.Rejestr(), nil), okno, obszar
}

// TestIzolacjaPlikowOgraniczaSciezkiModeluTylkoGdyWlaczona: przy włączonym punkcie „pliki” model czyta z katalogu okna, a ścieżka obca i dowiązanie wychodzące poza katalog są odmową; przy wyłączonym zachowanie zostaje bez zmian.
func TestIzolacjaPlikowOgraniczaSciezkiModeluTylkoGdyWlaczona(t *testing.T) {
	obcy := filepath.Join(t.TempDir(), "obcy.txt")
	if err := os.WriteFile(obcy, []byte("sekret"), 0o600); err != nil {
		t.Fatal(err)
	}

	guard, okno, obszar := zbudujIzolacjeSciezek(t, true)
	wlasny := filepath.Join(obszar, "wlasny.txt")
	if err := os.WriteFile(wlasny, []byte("moj"), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	if err := guard.SprawdzOdczyt(ctx, okno.Id, wlasny); err != nil {
		t.Errorf("plik we własnym katalogu okna odrzucony: %v", err)
	}
	err := guard.SprawdzOdczyt(ctx, okno.Id, obcy)
	if err == nil {
		t.Fatal("plik spoza katalogu okna przeszedł mimo włączonej izolacji plików")
	}
	if kod := protocol.BladZeZrodla(shared.ErrorCodeInternalError, err).Code; kod != shared.ErrorCodePermissionDenied {
		t.Errorf("kod odmowy %q, oczekiwano permission_denied", kod)
	}
	if runtime.GOOS != "windows" {
		dowiazanie := filepath.Join(obszar, "wyjscie.txt")
		if err := os.Symlink(obcy, dowiazanie); err != nil {
			t.Fatalf("dowiązanie: %v", err)
		}
		if err := guard.SprawdzOdczyt(ctx, okno.Id, dowiazanie); err == nil {
			t.Error("dowiązanie wewnątrz katalogu okna, wskazujące poza niego, przeszło")
		}
	}

	// Okno bez włączonego punktu „pliki” nie jest ograniczane.
	wylaczona, oknoWylaczone, _ := zbudujIzolacjeSciezek(t, false)
	if err := wylaczona.SprawdzOdczyt(ctx, oknoWylaczone.Id, obcy); err != nil {
		t.Errorf("izolacja plików wyłączona, a ścieżka obca odrzucona: %v", err)
	}
}

// TestMontazWpinaGuardSciezekModelu: rdzeń złożony przez montaż ma mechanizm guard ścieżek, więc izolacja plików nie zależy od ręcznego wpięcia w teście.
func TestMontazWpinaGuardSciezekModelu(t *testing.T) {
	u := zmontujDrogeWejscia(t, pocztaDziala)
	if u.rdzen.Rdzen.sciezki == nil {
		t.Fatal("montaż nie wpiął mechanizmu guard ścieżek z żądań modelu")
	}
}

// TestSciezkiZLadunkuPomijaPustePolaINieprawidloweKsztalty: pole puste, nieobecne albo innego kształtu nie jest ścieżką do sprawdzenia.
func TestSciezkiZLadunkuPomijaPustePolaINieprawidloweKsztalty(t *testing.T) {
	pola := []poleSciezki{{Nazwa: "sourcePath"}}
	for _, ladunek := range []string{``, `nie json`, `{}`, `{"sourcePath":null}`, `{"sourcePath":"  "}`, `{"sourcePath":5}`} {
		if got := sciezkiZLadunku(json.RawMessage(ladunek), pola); len(got) != 0 {
			t.Errorf("ładunek %q dał ścieżki %v", ladunek, got)
		}
	}
	if got := sciezkiZLadunku(json.RawMessage(`{"sourcePath":" /a/b.png "}`), pola); len(got) != 1 || got[0] != "/a/b.png" {
		t.Errorf("ścieżka z odstępami: %v", got)
	}
}
