package dane

import (
	"context"
	"path/filepath"
	"testing"

	"danacoconsole/server/internal/store"
	"danacoconsole/shared"
)

// Pamięć współdzielona (poziom szerszy niż projekt) łączy projekty jednego
// konta; wpis konta drugiego nie może do niej trafić, ani zostać odczytany,
// przestawiony czy skasowany po samym identyfikatorze.
func TestPamiecProjektuNieWychodziPozaKonto(t *testing.T) {
	ctx := context.Background()
	baza, err := store.Otworz(filepath.Join(t.TempDir(), "dane.sqlite"))
	if err != nil {
		t.Fatalf("nie można otworzyć bazy: %v", err)
	}
	t.Cleanup(func() { _ = baza.Zamknij() })
	zestaw, err := Otworz(ctx, baza)
	if err != nil {
		t.Fatalf("nie można otworzyć repozytoriów: %v", err)
	}
	t.Cleanup(func() { _ = zestaw.Zamknij() })

	konto := func(login string, utworzono int64) int64 {
		id, err := zestaw.KontoWlasciciela.ZalozKonto(ctx, KontoWlasciciela{
			Login: login, Email: login + "@danaco.sprawdzian", Potwierdzone: true, Utworzono: utworzono,
		})
		if err != nil {
			t.Fatalf("konto %s: %v", login, err)
		}
		return id
	}
	ctxA, ctxB := ZKontemOperatora(ctx, konto("pierwszy", 1)), ZKontemOperatora(ctx, konto("drugi", 2))
	repo := zestaw.PrzestrzenRobocza
	// Czynności na pojedynczym wpisie rdzeń bierze asercją typu, nie z portu.
	pojedynczy, ok := repo.(interface {
		WpisPamieciPoIdentyfikatorze(ctx context.Context, identyfikator string) (WpisPamieciProjektu, bool, error)
		UsunWpisPamieci(ctx context.Context, identyfikator string) (bool, error)
		PrzestawZasiegWpisuPamieci(ctx context.Context, identyfikator string,
			poziom shared.ConfigScope, kluczZasiegu string) (WpisPamieciProjektu, error)
	})
	if !ok {
		t.Fatal("repozytorium przestrzeni roboczej nie niesie czynności na pojedynczym wpisie")
	}

	projekt := func(ctx context.Context, kod string) Projekt {
		p, err := repo.ZalozProjekt(ctx, kod, kod, nil)
		if err != nil {
			t.Fatalf("projekt %s: %v", kod, err)
		}
		return p
	}
	pA1, pA2, pB := projekt(ctxA, "pr-a1"), projekt(ctxA, "pr-a2"), projekt(ctxB, "pr-b")

	wspolny, err := repo.ZapiszWpisPamieci(ctxA, WpisPamieciProjektu{
		ProjektID: pA1.ID, Identyfikator: "wp-a-wspolny", Tresc: "tajne ustalenie konta A",
		Poziom: shared.ConfigScopeGlobal,
	})
	if err != nil {
		t.Fatalf("wpis konta A: %v", err)
	}

	// Własne konto widzi wpis współdzielony z innego projektu.
	wspolneA, err := repo.WpisyPamieciWspoldzielone(ctxA, pA2.ID, 0)
	if err != nil || len(wspolneA) != 1 || wspolneA[0].Identyfikator != wspolny.Identyfikator {
		t.Fatalf("konto A powinno widzieć wpis współdzielony: %+v (%v)", wspolneA, err)
	}
	// Konto drugie nie widzi niczego.
	wspolneB, err := repo.WpisyPamieciWspoldzielone(ctxB, pB.ID, 0)
	if err != nil {
		t.Fatalf("wpisy współdzielone konta B: %v", err)
	}
	if len(wspolneB) != 0 {
		t.Fatalf("konto B widzi pamięć współdzieloną konta A: %+v", wspolneB)
	}

	// Rachunek wpisów objętych zasadą retencji liczy tylko wpisy konta żądania.
	granica := "9999-12-31T00:00:00.000Z"
	if liczba, err := zestaw.KontekstyPamieci.LiczbaWpisowPamieciProfilu(ctxA, granica); err != nil || liczba != 1 {
		t.Fatalf("konto A: oczekiwano 1 wpisu, jest %d (%v)", liczba, err)
	}
	if liczba, err := zestaw.KontekstyPamieci.LiczbaWpisowPamieciProfilu(ctxB, granica); err != nil || liczba != 0 {
		t.Fatalf("konto B liczy cudze wpisy: %d (%v)", liczba, err)
	}

	if _, jest, err := pojedynczy.WpisPamieciPoIdentyfikatorze(ctxB, wspolny.Identyfikator); err != nil || jest {
		t.Fatalf("konto B odczytało cudzy wpis po identyfikatorze: jest=%v err=%v", jest, err)
	}
	if usunieto, err := pojedynczy.UsunWpisPamieci(ctxB, wspolny.Identyfikator); err != nil || usunieto {
		t.Fatalf("konto B skasowało cudzy wpis: usunieto=%v err=%v", usunieto, err)
	}
	if _, err := pojedynczy.PrzestawZasiegWpisuPamieci(ctxB, wspolny.Identyfikator, shared.ConfigScopeProject, "pr-b"); err == nil {
		t.Fatal("konto B przestawiło zasięg cudzego wpisu")
	}
	if _, err := repo.ZapiszWpisPamieci(ctxB, WpisPamieciProjektu{
		ProjektID: pB.ID, Identyfikator: wspolny.Identyfikator, Tresc: "nadpisane przez B",
		Poziom: shared.ConfigScopeGlobal,
	}); err == nil {
		t.Fatal("konto B nadpisało cudzy wpis")
	}
	zachowany, jest, err := pojedynczy.WpisPamieciPoIdentyfikatorze(ctxA, wspolny.Identyfikator)
	if err != nil || !jest || zachowany.Tresc != "tajne ustalenie konta A" || zachowany.ProjektID != pA1.ID {
		t.Fatalf("wpis konta A został zmieniony: %+v jest=%v err=%v", zachowany, jest, err)
	}
}
