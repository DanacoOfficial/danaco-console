package dane

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"danacoconsole/server/internal/store"
)

// Skrót kodu potwierdzenia jest kluczem głównym drogi, a kod ma milion wartości:
// kolizja z drogą żywą jest odmową nazwaną (wołający losuje inny kod), a droga
// dawno po terminie nie zajmuje miejsca nowemu kodowi.
func TestZalozPotwierdzenie_KolizjaIZaleglePoTerminie(t *testing.T) {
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
	repo := zestaw.KontoWlasciciela

	teraz := time.Now().UnixMilli()
	zywa := PotwierdzenieTozsamosci{Skrot: "skrot-zywy", Cel: CelWeryfikacja,
		Wygasa: teraz + time.Hour.Milliseconds(), Utworzono: teraz}
	if err := repo.ZalozPotwierdzenie(ctx, zywa); err != nil {
		t.Fatalf("pierwsza droga: %v", err)
	}
	if err := repo.ZalozPotwierdzenie(ctx, zywa); !errors.Is(err, ErrKolizjaWiersza) {
		t.Fatalf("ten sam skrót powinien dać ErrKolizjaWiersza, jest: %v", err)
	}

	dawna := PotwierdzenieTozsamosci{Skrot: "skrot-dawny", Cel: CelOdzyskanie,
		Wygasa: teraz - 30*24*time.Hour.Milliseconds(), Utworzono: teraz - 31*24*time.Hour.Milliseconds()}
	if _, err := baza.DB.Exec(`INSERT INTO potwierdzenie_tozsamosci (skrot, cel, wygasa, uzyte, utworzono)
		VALUES (?, ?, ?, 1, ?)`, dawna.Skrot, dawna.Cel, dawna.Wygasa, dawna.Utworzono); err != nil {
		t.Fatalf("przygotowanie drogi dawnej: %v", err)
	}
	nowa := PotwierdzenieTozsamosci{Skrot: "skrot-dawny", Cel: CelWeryfikacja,
		Wygasa: teraz + time.Hour.Milliseconds(), Utworzono: teraz}
	if err := repo.ZalozPotwierdzenie(ctx, nowa); err != nil {
		t.Fatalf("droga po terminie nie powinna blokować nowej: %v", err)
	}
}
