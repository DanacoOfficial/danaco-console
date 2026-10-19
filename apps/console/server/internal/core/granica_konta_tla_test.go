// Plik mierzy granicę konta w pracy, którą rdzeń prowadzi poza żądaniem: przegląd startowy
// zleceń asystenta i domknięcie przebiegu budowania. Kontekst życia rdzenia konta nie niesie,
// a zapytania tych bytów są zawężone do konta, więc praca konta drugiego wymaga jawnego wskazania.
package core

import (
	"context"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"danacoconsole/server/internal/dane"
	"danacoconsole/server/internal/injection"
	"danacoconsole/server/internal/session"
	"danacoconsole/server/internal/store"
	"danacoconsole/shared"
)

// zalozDwaKontaWBazie otwiera świeżą bazę z repozytoriami i zakłada dwa konta Operatora.
func zalozDwaKontaWBazie(t *testing.T) (*dane.Zestaw, int64, int64) {
	t.Helper()

	baza, err := store.Otworz(filepath.Join(t.TempDir(), "dane.sqlite"))
	if err != nil {
		t.Fatalf("nie można otworzyć bazy sprawdzianu: %v", err)
	}
	t.Cleanup(func() { _ = baza.Zamknij() })
	if err := baza.Migruj(); err != nil {
		t.Fatalf("migracje nie doszły do skutku: %v", err)
	}
	repozytoria, err := dane.Otworz(context.Background(), baza)
	if err != nil {
		t.Fatalf("nie można złożyć repozytoriów: %v", err)
	}
	pierwsze, err := repozytoria.KontoWlasciciela.ZalozKonto(context.Background(), dane.KontoWlasciciela{
		Login: "pierwszy", Email: "pierwszy@danaco.sprawdzian", Potwierdzone: true, Utworzono: 1,
	})
	if err != nil {
		t.Fatalf("konto pierwsze: %v", err)
	}
	drugie, err := repozytoria.KontoWlasciciela.ZalozKonto(context.Background(), dane.KontoWlasciciela{
		Login: "drugi", Email: "drugi@danaco.sprawdzian", Potwierdzone: true, Utworzono: 2,
	})
	if err != nil {
		t.Fatalf("konto drugie: %v", err)
	}
	return repozytoria, pierwsze, drugie
}

// TestPrzegladStartowyDomykaZleceniaKontaDrugiego mierzy skutek w bazie: zlecenie konta drugiego
// zastane w `running` po restarcie ma stanąć w `failed`, tak jak zlecenie konta pierwszego.
func TestPrzegladStartowyDomykaZleceniaKontaDrugiego(t *testing.T) {
	repozytoria, pierwsze, drugie := zalozDwaKontaWBazie(t)
	zycie := context.Background()
	nadzorca := session.NowyNadzorca()

	kodyZlecen := map[int64]string{}
	for _, konto := range []int64{pierwsze, drugie} {
		sesja := nadzorca.Rejestr().ZalozSesje("sesja przeglądu", "", konto)
		okno, err := nadzorca.Rejestr().OtworzOkno(sesja.Id, session.Ustawienia{Modul: "communication"})
		if err != nil {
			t.Fatalf("okno konta %d: %v", konto, err)
		}
		kontekstKonta := dane.ZKontemOperatora(zycie, konto)
		zapisane, err := repozytoria.Asystent.ZapiszZlecenie(kontekstKonta, dane.ZlecenieAsystenta{
			Kod: "zlecenie-konta-" + okno.Id, OknoKod: okno.Id, Stan: string(shared.AssistantActionStatusRunning),
			Droga: "text", Utworzono: 1, Zaktualizowano: 1,
		})
		if err != nil {
			t.Fatalf("zlecenie konta %d: %v", konto, err)
		}
		kodyZlecen[konto] = zapisane.Kod
	}

	adapter := nowyAdapterAsystenta(repozytoria.Asystent)
	adapter.nadzorca, adapter.zycie = nadzorca, zycie
	adapter.domknijZastaneZlecenia(zycie)

	for konto, kod := range kodyZlecen {
		zlecenie, err := repozytoria.Asystent.Zlecenie(dane.ZKontemOperatora(zycie, konto), kod)
		if err != nil {
			t.Fatalf("odczyt zlecenia konta %d: %v", konto, err)
		}
		if zlecenie.Stan != string(shared.AssistantActionStatusFailed) {
			t.Errorf("zlecenie konta %d po przeglądzie startowym stoi w stanie %q, miało stanąć w %q",
				konto, zlecenie.Stan, shared.AssistantActionStatusFailed)
		}
	}
}

// uchwytKoncowy to proces, który od razu kończy się powodzeniem i nie niesie żadnego wyjścia.
type uchwytKoncowy struct{}

func (uchwytKoncowy) Pid() int                { return 0 }
func (uchwytKoncowy) Wejscie() io.WriteCloser { return nil }
func (uchwytKoncowy) Wyjscie() io.Reader      { return strings.NewReader("") }
func (uchwytKoncowy) Diagnostyka() io.Reader  { return strings.NewReader("") }
func (uchwytKoncowy) Czekaj() error           { return nil }
func (uchwytKoncowy) Ubij() error             { return nil }

// TestBudowanieKontaDrugiegoDomykaSieWBazie mierzy skutek w bazie: przebieg zamówiony przez
// konto drugie ma po zakończeniu procesu stanąć w `succeeded`, a nie zostać w `running`.
func TestBudowanieKontaDrugiegoDomykaSieWBazie(t *testing.T) {
	repozytoria, _, drugie := zalozDwaKontaWBazie(t)
	zycie := context.Background()
	kontekstKonta := dane.ZKontemOperatora(zycie, drugie)

	adapter := nowyAdapterDevelopera(session.NowyRejestr(), nil).ZTrwaloscia(repozytoria.Developer)
	przebieg := &przebiegBudowania{
		kod: "bud-konta-drugiego", oknoKod: "okno-konta-drugiego", zadanie: "test",
		kontekst: kontekstKonta, stan: shared.BuildStatusRunning,
		uchwyt: uchwytKoncowy{}, koniec: make(chan struct{}),
	}
	if err := repozytoria.Developer.ZapiszPrzebieg(kontekstKonta, dane.PrzebiegBudowania{
		Kod: przebieg.kod, OknoKod: przebieg.oknoKod, Zadanie: przebieg.zadanie,
		Stan: shared.BuildStatusRunning,
	}); err != nil {
		t.Fatalf("zapis przebiegu konta drugiego: %v", err)
	}
	gotowe := make(chan struct{}, 2)
	gotowe <- struct{}{}
	gotowe <- struct{}{}

	adapter.pilnujBudowania(przebieg, gotowe)

	wiersze, err := repozytoria.Developer.Przebiegi(kontekstKonta, przebieg.oknoKod, "", 0)
	if err != nil || len(wiersze) != 1 {
		t.Fatalf("odczyt przebiegu konta drugiego: wiersze=%d err=%v", len(wiersze), err)
	}
	if wiersze[0].Stan != shared.BuildStatusSucceeded {
		t.Errorf("przebieg konta drugiego po zakończeniu procesu stoi w stanie %q, miał stanąć w %q",
			wiersze[0].Stan, shared.BuildStatusSucceeded)
	}
}

// TestKompletKontekstuOknaKontaDrugiegoLeziNaJegoKoncie mierzy skutek w bazie: komplet kontekstu
// zapisany przy oknie konta drugiego jest ustawieniem tego konta, a nie konta najstarszego.
func TestKompletKontekstuOknaKontaDrugiegoLeziNaJegoKoncie(t *testing.T) {
	repozytoria, pierwsze, drugie := zalozDwaKontaWBazie(t)
	zycie := context.Background()
	kontekstDrugiego := dane.ZKontemOperatora(zycie, drugie)
	kontekstPierwszego := dane.ZKontemOperatora(zycie, pierwsze)

	magazyn := nowyMagazynKontekstu(zycie, repozytoria.Konfiguracja, nil)
	magazyn.Zapisz(kontekstDrugiego, "okno-konta-drugiego", shared.ContextBundle{Prompt: wskaznik("tajny prompt drugiego")})

	if _, jest, err := repozytoria.Konfiguracja.Odczytaj(kontekstDrugiego, shared.ConfigScopeWindow,
		"okno-konta-drugiego", kluczKompletuKontekstu); err != nil || !jest {
		t.Errorf("konto drugie nie czyta własnego kompletu kontekstu: jest=%v err=%v", jest, err)
	}
	if _, jest, err := repozytoria.Konfiguracja.Odczytaj(kontekstPierwszego, shared.ConfigScopeWindow,
		"okno-konta-drugiego", kluczKompletuKontekstu); err != nil || jest {
		t.Errorf("konto pierwsze czyta komplet kontekstu okna konta drugiego: jest=%v err=%v", jest, err)
	}
}

// TestZaczepKontaDrugiegoTrafiaDoJegoDziennika mierzy skutek w bazie: zdarzenie zaczepu z tury
// konta drugiego ma leżeć na koncie drugim i nie pokazać się kontu pierwszemu.
func TestZaczepKontaDrugiegoTrafiaDoJegoDziennika(t *testing.T) {
	repozytoria, pierwsze, drugie := zalozDwaKontaWBazie(t)
	zycie := context.Background()
	kontekstDrugiego := dane.ZKontemOperatora(zycie, drugie)
	kontekstPierwszego := dane.ZKontemOperatora(zycie, pierwsze)

	odbior := nowyOdbiorZdarzenWykonawczych(zycie, repozytoria, nil)
	// Haczyk woła kanał z gorutyny tury, więc kontekst wywołania nie jest tym, który go wydał.
	haczyk := odbior.HaczykZaczepow(kontekstDrugiego, "okno-konta-drugiego", "wiadomosc-1")
	haczyk(injection.ZdarzenieZaczepu{
		Podtyp: "hook_started", IdZaczepu: "zaczep-1", Nazwa: "zaczep konta drugiego",
		Zdarzenie: "UserPromptSubmit",
	})

	wlasne, err := repozytoria.ZdarzeniaWykonawcze.ZaczepyOkna(kontekstDrugiego, "okno-konta-drugiego", 0)
	if err != nil {
		t.Fatalf("odczyt zaczepów konta drugiego: %v", err)
	}
	if len(wlasne) != 1 {
		t.Errorf("konto drugie widzi %d zdarzeń zaczepu swojego okna, miało widzieć jedno", len(wlasne))
	}
	cudze, err := repozytoria.ZdarzeniaWykonawcze.ZaczepyOkna(kontekstPierwszego, "okno-konta-drugiego", 0)
	if err != nil {
		t.Fatalf("odczyt zaczepów okna konta drugiego z konta pierwszego: %v", err)
	}
	if len(cudze) != 0 {
		t.Errorf("konto pierwsze widzi %d zdarzeń zaczepu okna konta drugiego", len(cudze))
	}
}

// TestWpisDziennikaDiagnostykiNiesieKontoZamawiajacego mierzy skutek w bazie: odmowa komendy
// konta drugiego, zapisana przez pisarza w tle, ma trafić do dziennika konta drugiego.
func TestWpisDziennikaDiagnostykiNiesieKontoZamawiajacego(t *testing.T) {
	repozytoria, pierwsze, drugie := zalozDwaKontaWBazie(t)
	zycie, zakoncz := context.WithCancel(context.Background())
	defer zakoncz()
	kontekstDrugiego := dane.ZKontemOperatora(zycie, drugie)
	kontekstPierwszego := dane.ZKontemOperatora(zycie, pierwsze)

	diagnostyka := nowyAdapterDiagnostyki(zycie, repozytoria.Diagnostyka)
	diagnostyka.ZapiszNiepowodzenie(kontekstDrugiego, NiepowodzenieKomendy{
		Komenda: shared.CommandSessionList,
		Blad:    shared.ErrorInfo{Code: shared.ErrorCodePermissionDenied, Message: "odmowa dla konta drugiego"},
	})
	diagnostyka.Zamknij()

	filtr := dane.FiltrDziennika{Zrodlo: string(shared.CommandSessionList)}
	wlasne, _, err := repozytoria.Diagnostyka.Wpisy(kontekstDrugiego, filtr)
	if err != nil {
		t.Fatalf("odczyt dziennika konta drugiego: %v", err)
	}
	if len(wlasne) != 1 {
		t.Errorf("dziennik konta drugiego niesie %d wpisów odmowy, miał jeden", len(wlasne))
	}
	cudze, _, err := repozytoria.Diagnostyka.Wpisy(kontekstPierwszego, filtr)
	if err != nil {
		t.Fatalf("odczyt dziennika konta pierwszego: %v", err)
	}
	if len(cudze) != 0 {
		t.Errorf("dziennik konta pierwszego niesie %d wpisów odmowy konta drugiego", len(cudze))
	}
}
