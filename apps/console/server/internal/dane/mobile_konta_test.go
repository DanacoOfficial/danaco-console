package dane

import (
	"context"
	"path/filepath"
	"testing"

	"danacoconsole/server/internal/store"
	"danacoconsole/shared"
)

// Liczba okien otwartych idzie do mobilnego centrum dowodzenia jednego konta;
// okna konta drugiego nie wchodzą do rachunku.
func TestLiczbaOtwartych_LiczyTylkoOknaKontaZadania(t *testing.T) {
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
	kontoA, kontoB := konto("pierwszy", 1), konto("drugi", 2)

	srodowisko, err := zestaw.Srodowiska.Pierwsze(ctx)
	if err != nil {
		t.Fatalf("środowisko: %v", err)
	}
	var modulID, kanalID int64
	if err := baza.DB.QueryRow("SELECT id FROM modul ORDER BY id LIMIT 1").Scan(&modulID); err != nil {
		t.Fatalf("moduł: %v", err)
	}
	if err := baza.DB.QueryRow("SELECT id FROM kanal_modelu ORDER BY id LIMIT 1").Scan(&kanalID); err != nil {
		t.Fatalf("kanał modelu: %v", err)
	}
	okno := func(kontoId int64, przyrostek string, otwarte int) {
		kartaID, err := zestaw.KartySesji.Zapewnij(ZKontemOperatora(ctx, kontoId), srodowisko.ID, kontoId, "karta "+przyrostek)
		if err != nil {
			t.Fatalf("karta %s: %v", przyrostek, err)
		}
		sesjaKod := "sesja-" + przyrostek
		sesjaID, err := zestaw.Sesje.Utworz(ctx, Sesja{KartaSesjiID: kartaID, Tytul: przyrostek,
			Stan: shared.SessionStatusActive, IdentyfikatorZewnetrzny: &sesjaKod})
		if err != nil {
			t.Fatalf("sesja %s: %v", przyrostek, err)
		}
		for i := 0; i < otwarte; i++ {
			kod := przyrostek + "-okno-" + string(rune('a'+i))
			if _, err := zestaw.Okna.Utworz(ctx, Okno{SesjaID: sesjaID, ModulID: modulID, KanalModeluID: kanalID,
				SrodowiskoWykonania: shared.ExecutionEnvLocal, TrybUprawnien: shared.PermissionModeManual,
				RolaOkna: shared.WindowRoleStandalone, Stan: shared.WindowStatusOpen,
				IdentyfikatorZewnetrzny: &kod}); err != nil {
				t.Fatalf("okno %s: %v", kod, err)
			}
		}
	}
	okno(kontoA, "a", 2)
	okno(kontoB, "b", 1)

	for kontoId, oczekiwane := range map[int64]int{kontoA: 2, kontoB: 1} {
		liczba, err := zestaw.Okna.LiczbaOtwartych(ZKontemOperatora(ctx, kontoId))
		if err != nil {
			t.Fatalf("liczba otwartych konta %d: %v", kontoId, err)
		}
		if liczba != oczekiwane {
			t.Errorf("konto %d: oczekiwano %d okien otwartych, jest %d", kontoId, oczekiwane, liczba)
		}
	}
}
