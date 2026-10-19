package dane

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"danacoconsole/server/internal/store"
)

// Powiadomienie i rejestracja urządzenia niosą konto, do którego należą; wiersz
// bez wskazania konta należy do konta najstarszego. Wykonawca doręczeń składa na
// tej podstawie adresy wołania, więc konto musi wracać z odczytu.
func TestPowiadomienia_NiosaKontoWlasciciela(t *testing.T) {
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
	pierwsze, drugie := konto("pierwszy", 1), konto("drugi", 2)
	urzadzenie, err := zestaw.Urzadzenia.Dodaj(ctx, Urzadzenie{Nazwa: "laptop", IdentyfikatorSprzetowy: "sprzet-1"})
	if err != nil {
		t.Fatalf("urządzenie: %v", err)
	}

	repo := NowePowiadomienia(baza.DB)
	for kontoId, klucz := range map[int64]string{pierwsze: "gniazdo-a", drugie: "gniazdo-b"} {
		if _, err := repo.Zarejestruj(ZKontemOperatora(ctx, kontoId), RejestracjaPowiadomien{
			UrzadzenieID: urzadzenie, KluczKanalu: klucz,
		}); err != nil {
			t.Fatalf("rejestracja konta %d: %v", kontoId, err)
		}
	}
	rejestracje, err := repo.AktywneRejestracje(ctx)
	if err != nil || len(rejestracje) != 2 {
		t.Fatalf("rejestracje: %+v (%v)", rejestracje, err)
	}
	for _, r := range rejestracje {
		oczekiwane := pierwsze
		if r.KluczKanalu == "gniazdo-b" {
			oczekiwane = drugie
		}
		if r.KontoID != oczekiwane {
			t.Errorf("rejestracja %q: konto %d, oczekiwano %d", r.KluczKanalu, r.KontoID, oczekiwane)
		}
	}

	teraz := time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
	wstaw := func(ctx context.Context, tytul string) {
		if _, err := repo.Wstaw(ctx, Powiadomienie{Tytul: tytul, NastepnaProba: teraz,
			Wygasa: "9999-12-31T00:00:00.000Z"}); err != nil {
			t.Fatalf("powiadomienie %q: %v", tytul, err)
		}
	}
	wstaw(ZKontemOperatora(ctx, drugie), "drugiego")
	wstaw(ctx, "zastane") // bez wskazania konta: należy do konta najstarszego
	nalezne, err := repo.Nalezne(ctx, teraz)
	if err != nil || len(nalezne) != 2 {
		t.Fatalf("należne: %+v (%v)", nalezne, err)
	}
	for _, p := range nalezne {
		oczekiwane := pierwsze
		if p.Tytul == "drugiego" {
			oczekiwane = drugie
		}
		if p.KontoID != oczekiwane {
			t.Errorf("powiadomienie %q: konto %d, oczekiwano %d", p.Tytul, p.KontoID, oczekiwane)
		}
	}
}
