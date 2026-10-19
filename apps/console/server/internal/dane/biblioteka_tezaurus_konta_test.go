package dane

import (
	"context"
	"path/filepath"
	"testing"

	"danacoconsole/server/internal/store"
)

// Relacja tezaurusa nie niesie własnego wskazania konta: wykaz i zdjęcie
// obejmują wyłącznie relacje etykiet ze słownika konta żądania.
func TestRelacjeTezaurusaNieWychodzaPozaKonto(t *testing.T) {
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
	repo := zestaw.Biblioteka

	zapisz := func(ctx context.Context, nazwa string) {
		if _, err := repo.ZapiszEtykieteSlownika(ctx, nazwa, nil); err != nil {
			t.Fatalf("etykieta %s: %v", nazwa, err)
		}
	}
	zapisz(ctxA, "umowa")
	zapisz(ctxA, "kontrakt")
	zapisz(ctxB, "faktura")
	zapisz(ctxB, "rachunek")
	if _, err := repo.UstawRelacjeTezaurusa(ctxA, "umowa", "kontrakt", "pokrewna", false); err != nil {
		t.Fatalf("relacja konta A: %v", err)
	}
	if _, err := repo.UstawRelacjeTezaurusa(ctxB, "faktura", "rachunek", "pokrewna", false); err != nil {
		t.Fatalf("relacja konta B: %v", err)
	}

	for kontoCtx, oczekiwana := range map[string]struct {
		ctx    context.Context
		zrodlo string
	}{"A": {ctxA, "umowa"}, "B": {ctxB, "faktura"}} {
		relacje, err := repo.RelacjeTezaurusa(oczekiwana.ctx)
		if err != nil {
			t.Fatalf("wykaz relacji konta %s: %v", kontoCtx, err)
		}
		if len(relacje) != 1 || relacje[0].Zrodlo != oczekiwana.zrodlo {
			t.Errorf("konto %s widzi relacje spoza swojego słownika: %+v", kontoCtx, relacje)
		}
	}

	// Zdjęcie relacji po samych nazwach etykiet nie sięga relacji konta drugiego.
	if _, err := repo.UstawRelacjeTezaurusa(ctxB, "umowa", "kontrakt", "pokrewna", true); err != nil {
		t.Fatalf("zdjęcie relacji: %v", err)
	}
	relacjeA, err := repo.RelacjeTezaurusa(ctxA)
	if err != nil || len(relacjeA) != 1 {
		t.Fatalf("relacja konta A zniknęła po zdjęciu przez konto B: %+v (%v)", relacjeA, err)
	}
	if _, err := repo.UstawRelacjeTezaurusa(ctxA, "umowa", "kontrakt", "pokrewna", true); err != nil {
		t.Fatalf("zdjęcie własnej relacji: %v", err)
	}
	if relacjeA, _ = repo.RelacjeTezaurusa(ctxA); len(relacjeA) != 0 {
		t.Fatalf("własna relacja nie została zdjęta: %+v", relacjeA)
	}
}
