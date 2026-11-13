// Sprawdzian mierzy kontowość PIN-u urządzenia (migracja 496): to samo
// urządzenie może nieść PIN dwóch kont, a wyszukanie i zdjęcie metody nie
// wychodzi poza konto żądania.
package dane

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"danacoconsole/server/internal/store"
)

func TestMetodaUrzadzeniaJestKontowa(t *testing.T) {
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
	repo := zestaw.Uwierzytelnienie

	urzadzenie := "urzadzenie-wspolne"
	zaloz := func(kontoId int64, kod string) {
		_, err := repo.ZalozMetode(ZKontemOperatora(ctx, kontoId), MetodaUwierzytelnienia{
			Kod: kod, Rodzaj: "pin", UrzadzenieKod: &urzadzenie, KontoId: kontoId,
			OdwolanieSekretu: "sejf:" + kod, Utworzono: 10,
		})
		if err != nil {
			t.Fatalf("PIN %s: %v", kod, err)
		}
	}
	zaloz(pierwsze, "pin-1")
	zaloz(drugie, "pin-2")

	for kontoId, oczekiwany := range map[int64]string{pierwsze: "pin-1", drugie: "pin-2"} {
		m, err := repo.MetodaUrzadzenia(ZKontemOperatora(ctx, kontoId), "pin", urzadzenie)
		if err != nil || m.Kod != oczekiwany {
			t.Fatalf("konto %d: oczekiwano %s, jest %q (%v)", kontoId, oczekiwany, m.Kod, err)
		}
	}
	m, err := repo.MetodaUrzadzeniaBezKonta(ctx, "pin", urzadzenie)
	if err != nil || m.Kod != "pin-1" {
		t.Fatalf("bez konta oczekiwano najstarszej (pin-1), jest %q (%v)", m.Kod, err)
	}
	if _, err := repo.MetodaUrzadzenia(ZKontemOperatora(ctx, drugie), "pin", "inne-urzadzenie"); !errors.Is(err, ErrBrakWiersza) {
		t.Fatalf("nieznane urządzenie powinno dać ErrBrakWiersza, jest %v", err)
	}

	// Zdjęcie cudzej metody po samym kodzie nie działa.
	zdjeta, err := repo.UsunMetode(ZKontemOperatora(ctx, drugie), "pin-1")
	if err != nil || zdjeta {
		t.Fatalf("konto drugie nie może zdjąć PIN-u pierwszego (zdjęta=%v, err=%v)", zdjeta, err)
	}
	zdjeta, err = repo.UsunMetode(ZKontemOperatora(ctx, pierwsze), "pin-1")
	if err != nil || !zdjeta {
		t.Fatalf("właściciel powinien zdjąć własny PIN (zdjęta=%v, err=%v)", zdjeta, err)
	}
}
