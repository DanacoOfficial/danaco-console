package dane

import (
	"context"
	"path/filepath"
	"testing"

	"danacoconsole/server/internal/store"
	"danacoconsole/shared"
)

// Praca zapisana przed rozdzieleniem kont (bez wskazania konta) należy do konta
// najstarszego: widzi ją ono i żądanie bez konta, a konto późniejsze nie.
func TestPamiecProjektuWierszeZastaneNalezaDoKontaNajstarszego(t *testing.T) {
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
	repo := zestaw.PrzestrzenRobocza

	// Wiersze powstają, zanim istnieje jakiekolwiek konto.
	p1, err := repo.ZalozProjekt(ctx, "zastany-1", "zastany-1", nil)
	if err != nil {
		t.Fatal(err)
	}
	p2, err := repo.ZalozProjekt(ctx, "zastany-2", "zastany-2", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.ZapiszWpisPamieci(ctx, WpisPamieciProjektu{
		ProjektID: p1.ID, Identyfikator: "wp-zastany", Tresc: "stare", Poziom: shared.ConfigScopeGlobal,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := zestaw.Biblioteka.ZapiszEtykieteSlownika(ctx, "stara-a", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := zestaw.Biblioteka.ZapiszEtykieteSlownika(ctx, "stara-b", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := zestaw.Biblioteka.UstawRelacjeTezaurusa(ctx, "stara-a", "stara-b", "pokrewna", false); err != nil {
		t.Fatal(err)
	}

	konto := func(login string, utworzono int64) context.Context {
		id, err := zestaw.KontoWlasciciela.ZalozKonto(ctx, KontoWlasciciela{
			Login: login, Email: login + "@danaco.sprawdzian", Potwierdzone: true, Utworzono: utworzono,
		})
		if err != nil {
			t.Fatal(err)
		}
		return ZKontemOperatora(ctx, id)
	}
	ctxA, ctxB := konto("pierwszy", 1), konto("drugi", 2)

	for nazwa, c := range map[string]context.Context{"najstarsze": ctxA, "bez konta": ctx} {
		w, err := repo.WpisyPamieciWspoldzielone(c, p2.ID, 0)
		if err != nil || len(w) != 1 {
			t.Fatalf("%s: wpis zastany powinien być widoczny: %+v (%v)", nazwa, w, err)
		}
		r, err := zestaw.Biblioteka.RelacjeTezaurusa(c)
		if err != nil || len(r) != 1 {
			t.Fatalf("%s: relacja zastana powinna być widoczna: %+v (%v)", nazwa, r, err)
		}
		if liczba, err := zestaw.KontekstyPamieci.LiczbaWpisowPamieciProfilu(c, "9999-12-31T00:00:00.000Z"); err != nil || liczba != 1 {
			t.Fatalf("%s: oczekiwano 1 wpisu, jest %d (%v)", nazwa, liczba, err)
		}
	}
	if w, err := repo.WpisyPamieciWspoldzielone(ctxB, p2.ID, 0); err != nil || len(w) != 0 {
		t.Fatalf("konto późniejsze widzi wpis zastany: %+v (%v)", w, err)
	}
	if r, err := zestaw.Biblioteka.RelacjeTezaurusa(ctxB); err != nil || len(r) != 0 {
		t.Fatalf("konto późniejsze widzi relację zastaną: %+v (%v)", r, err)
	}
	// Konto najstarsze może zdjąć zastaną relację.
	if _, err := zestaw.Biblioteka.UstawRelacjeTezaurusa(ctxA, "stara-a", "stara-b", "pokrewna", true); err != nil {
		t.Fatal(err)
	}
	if r, _ := zestaw.Biblioteka.RelacjeTezaurusa(ctxA); len(r) != 0 {
		t.Fatalf("relacja nie zdjęta: %+v", r)
	}
}
