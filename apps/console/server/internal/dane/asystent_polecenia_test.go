package dane

import (
	"context"
	"path/filepath"
	"testing"

	"danacoconsole/server/internal/store"
)

// PrzyjmijPolecenie zapisuje zlecenie tym samym zapytaniem co ZapiszZlecenie,
// które niesie dwa argumenty konta (wskazanie przy zakładaniu i warunek przy
// aktualizacji); pominięte, wywracały każde przyjęcie polecenia asystenta.
func TestPrzyjmijPolecenie_ZapisujeZlecenieIWpisWKoncieWolajacego(t *testing.T) {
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
	ctxPierwszego, ctxDrugiego := ZKontemOperatora(ctx, pierwsze), ZKontemOperatora(ctx, drugie)

	repo := zestaw.Asystent
	zlecenie, wpis, err := repo.PrzyjmijPolecenie(ctxDrugiego,
		ZlecenieAsystenta{Kod: "zl-polecenie", OknoKod: "okno-1", Stan: "queued", Droga: "text"},
		WpisDziennikaAsystenta{Kod: "wp-polecenie", Rodzaj: "command", Tresc: "zrób to"})
	if err != nil {
		t.Fatalf("przyjęcie polecenia: %v", err)
	}
	if zlecenie.Kod != "zl-polecenie" || wpis.ZlecenieKod == nil || *wpis.ZlecenieKod != "zl-polecenie" {
		t.Fatalf("zapisano inaczej, niż zlecono: %+v / %+v", zlecenie, wpis)
	}
	if _, err := repo.Zlecenie(ctxDrugiego, "zl-polecenie"); err != nil {
		t.Fatalf("zlecenie konta wołającego nie jest widoczne: %v", err)
	}
	if _, err := repo.Zlecenie(ctxPierwszego, "zl-polecenie"); err == nil {
		t.Fatal("zlecenie drugiego konta jest widoczne dla pierwszego")
	}
}
