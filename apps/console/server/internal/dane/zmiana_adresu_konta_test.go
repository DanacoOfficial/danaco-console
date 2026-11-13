package dane

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"danacoconsole/server/internal/store"
)

// Zapytania zmiany adresu przechodzą przez prawdziwą bazę: literał pustego
// napisu w COALESCE i NULLIF jest częścią składni, a jego brak wywracał każde
// zamówienie zmiany adresu błędem przygotowania zapytania.
func TestZmianaAdresuKonta_CyklZamowieniaIZamkniecia(t *testing.T) {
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

	kontoId, err := zestaw.KontoWlasciciela.ZalozKonto(ctx, KontoWlasciciela{
		Login: "zmiana", Email: "stary@danaco.sprawdzian", Potwierdzone: true, Utworzono: 1,
	})
	if err != nil {
		t.Fatalf("konto: %v", err)
	}
	ctxKonta := ZKontemOperatora(ctx, kontoId)
	repo := zestaw.ZmianaAdresu

	zamowienie := func(utworzono int64, ip, urzadzenie string) ZmianaAdresuKonta {
		return ZmianaAdresuKonta{
			KontoId: kontoId, AdresNowy: "nowy@danaco.sprawdzian", AdresPoprzedni: "stary@danaco.sprawdzian",
			SkrotKodu: "kod", SkrotWycofania: "wycofanie-" + ip, WygasaKod: 100, WygasaWycofanie: 200,
			Utworzono: utworzono, ZrodloIP: ip, Urzadzenie: urzadzenie,
		}
	}
	if err := repo.ZamowZmianeAdresu(ctxKonta, zamowienie(10, "203.0.113.7", "laptop")); err != nil {
		t.Fatalf("zamówienie ze źródłem: %v", err)
	}
	czynna, err := repo.ZmianaCzynnaKonta(ctxKonta)
	if err != nil {
		t.Fatalf("zmiana czynna: %v", err)
	}
	if czynna.ZrodloIP != "203.0.113.7" || czynna.Urzadzenie != "laptop" || czynna.Zamkniete {
		t.Fatalf("zmiana czynna odczytana błędnie: %+v", czynna)
	}

	// Źródło puste ma się zapisać jako brak wartości i wrócić jako pusty napis.
	if err := repo.ZamowZmianeAdresu(ctxKonta, zamowienie(20, "", "")); err != nil {
		t.Fatalf("zamówienie bez źródła: %v", err)
	}
	czynna, err = repo.ZmianaCzynnaKonta(ctxKonta)
	if err != nil || czynna.Utworzono != 20 || czynna.ZrodloIP != "" || czynna.Urzadzenie != "" {
		t.Fatalf("zmiana czynna po drugim zamówieniu: %+v (%v)", czynna, err)
	}

	if proby, err := repo.OdnotujPomylke(ctxKonta, kontoId, 20); err != nil || proby != 1 {
		t.Fatalf("licznik pomyłek: %d (%v)", proby, err)
	}
	if _, err := repo.ZmianaPoSkrocieWycofania(ctx, "wycofanie-"); err != nil {
		t.Fatalf("zmiana po skrócie wycofania: %v", err)
	}
	if err := repo.ZamknijZmiane(ctxKonta, kontoId, 20); err != nil {
		t.Fatalf("zamknięcie: %v", err)
	}
	if _, err := repo.ZmianaCzynnaKonta(ctxKonta); !errors.Is(err, ErrBrakWiersza) {
		t.Fatalf("po zamknięciu nie powinno być zmiany czynnej, jest: %v", err)
	}
}

// Adres zajęty przez inne konto między zamówieniem a potwierdzeniem zmiany jest
// kolizją nazwaną, nie surowym błędem systemu bazy.
func TestUstawAdresKonta_KolizjaAdresu(t *testing.T) {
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
	if err := zestaw.KontoWlasciciela.UstawAdresKonta(ctx, drugie, "pierwszy@danaco.sprawdzian"); !errors.Is(err, ErrKolizjaWiersza) {
		t.Fatalf("adres cudzego konta powinien dać ErrKolizjaWiersza, jest: %v", err)
	}
	if err := zestaw.KontoWlasciciela.UstawAdresKonta(ctx, pierwsze, "nowy@danaco.sprawdzian"); err != nil {
		t.Fatalf("wolny adres: %v", err)
	}
}
