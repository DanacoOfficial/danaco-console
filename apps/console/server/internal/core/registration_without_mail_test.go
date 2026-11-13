package core

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"danacoconsole/server/internal/dane"
	"danacoconsole/server/internal/protocol"
	"danacoconsole/shared"
)

// Rejestracja wymaga wysłanego listu (debugowanie serwera 09.10.2026); konta założone wcześniej logują się bez zmian.

// TestRejestracjaBezKontaNadawczegoOdmowiona: bez konta nadawczego rejestracja odmawia i nic nie zapisuje.
func TestRejestracjaBezKontaNadawczegoOdmowiona(t *testing.T) {
	u := zmontujDrogeWejscia(t, pocztaBrak)

	odmowa := wykonajOdmowna(t, u.rdzen, u.zycie, shared.CommandAuthRegister,
		shared.AuthRegisterRequest{Login: loginSprawdzianu, Email: adresSprawdzianu, Password: hasloPierwsze})
	sprawdzOdmoweBezPoczty(t, odmowa)

	if ile := liczbaWierszy(t, u, `SELECT COUNT(*) FROM konto_wlasciciela`); ile != 0 {
		t.Errorf("odmowa rejestracji zostawiła kont: %d, oczekiwane 0", ile)
	}
	if _, jest := znacznikWMagazyniePoswiadczen(t, u); jest {
		t.Error("odmowa rejestracji zostawiła znacznik bramki bez poczty")
	}
	wykonajOdmowna(t, u.rdzen, u.zycie, shared.CommandAuthLogin, shared.AuthLoginRequest{
		Method: shared.AuthMethodKindPassword,
		Login:  wskaznik(loginSprawdzianu),
		Secret: wskaznik(hasloPierwsze),
	})
}

// TestRejestracjaPrzyNieosiagalnejPoczcieCofnieta: list nie wyszedł, więc rejestracja jest cofana w całości.
func TestRejestracjaPrzyNieosiagalnejPoczcieCofnieta(t *testing.T) {
	u := zmontujDrogeWejscia(t, pocztaNieosiagalna)

	odmowa := wykonajOdmowna(t, u.rdzen, u.zycie, shared.CommandAuthRegister,
		shared.AuthRegisterRequest{Login: loginSprawdzianu, Email: adresSprawdzianu, Password: hasloPierwsze})
	sprawdzOdmoweBezPoczty(t, odmowa)

	if ile := liczbaWierszy(t, u, `SELECT COUNT(*) FROM konto_wlasciciela`); ile != 0 {
		t.Errorf("rejestracja z nieodesłanym listem zostawiła kont: %d, oczekiwane 0", ile)
	}
	if _, jest := znacznikWMagazyniePoswiadczen(t, u); jest {
		t.Error("rejestracja z nieodesłanym listem zostawiła znacznik bramki bez poczty")
	}
}

// TestKontoZalozoneBezPocztyLogujeSieDalej odtwarza konto sprzed zmiany (niepotwierdzone, ze znacznikiem) i wchodzi hasłem.
func TestKontoZalozoneBezPocztyLogujeSieDalej(t *testing.T) {
	u := zmontujDrogeWejscia(t, pocztaBrak)
	zalozKontoSprzedZmiany(t, u)

	if ile := liczbaWierszy(t, u, `SELECT COUNT(*) FROM konto_wlasciciela WHERE potwierdzone = 0`); ile != 1 {
		t.Fatalf("konto sprzed zmiany ma być niepotwierdzone, takich kont: %d", ile)
	}

	var wejscie shared.AuthLoginResponse
	wykonajUdana(t, u.rdzen, u.zycie, shared.CommandAuthLogin, shared.AuthLoginRequest{
		Method: shared.AuthMethodKindPassword,
		Login:  wskaznik(loginSprawdzianu),
		Secret: wskaznik(hasloPierwsze),
	}, &wejscie)
	if strings.TrimSpace(wejscie.Session.Token) == "" {
		t.Error("konto założone bez poczty: wejście hasłem oddało sesję bez tokenu")
	}
}

// sprawdzOdmoweBezPoczty pilnuje kodu i maszynowego powodu, po którym okno rozpoznaje przyczynę odmowy.
func sprawdzOdmoweBezPoczty(t *testing.T, odmowa protocol.Blad) {
	t.Helper()
	if odmowa.Code != shared.ErrorCodePermissionDenied {
		t.Errorf("kod odmowy rejestracji: %q, oczekiwany %q", odmowa.Code, shared.ErrorCodePermissionDenied)
	}
	var szczegoly struct {
		Powod string `json:"powod"`
	}
	if err := json.Unmarshal(odmowa.Details, &szczegoly); err != nil || szczegoly.Powod != PowodRejestracjaBezPoczty {
		t.Errorf("powód odmowy rejestracji: %s, oczekiwany %q", string(odmowa.Details), PowodRejestracjaBezPoczty)
	}
}

// zalozKontoSprzedZmiany odtwarza konto założone dawną rejestracją bez poczty: konto, kotwica hasła, znacznik w magazynie poświadczeń.
func zalozKontoSprzedZmiany(t *testing.T, u testRunnerWejscia) {
	t.Helper()
	zalozKontoAdapterem(t, u, loginSprawdzianu, adresSprawdzianu, hasloPierwsze, true)
}

// zalozKontoAdapterem zakłada konto tymi samymi krokami adaptera co dawna rejestracja; rejestracja z sieci zakłada już tylko pierwsze konto.
func zalozKontoAdapterem(t *testing.T, u testRunnerWejscia, login, email, haslo string, bezPoczty bool) int64 {
	t.Helper()
	repozytoria, err := dane.Otworz(u.zycie, u.baza)
	if err != nil {
		t.Fatalf("nie można otworzyć repozytoriów sprawdzianu: %v", err)
	}
	a := nowyAdapterUwierzytelnienia(repozytoria.Uwierzytelnienie).
		ZMagazynemPoswiadczen(dane.NowyMagazynPoswiadczenPlikowy(u.katalog)).
		ZKontem(repozytoria.KontoWlasciciela)
	teraz := time.Now().UnixMilli()
	kontoId, err := a.konto.ZalozKonto(u.zycie, dane.KontoWlasciciela{
		Login: login, Email: email, Potwierdzone: false, Utworzono: teraz,
	})
	if err != nil {
		t.Fatalf("nie można założyć konta %q: %v", login, err)
	}
	if _, err := a.zalozMetode(u.zycie, dane.MetodaUwierzytelnienia{
		Rodzaj: shared.AuthMethodKindPassword, Etykieta: wskaznikTekstu("Hasło konta"),
		Kotwica: true, KontoId: kontoId, Utworzono: teraz,
	}, haslo); err != nil {
		t.Fatalf("nie można założyć hasła konta %q: %v", login, err)
	}
	if bezPoczty {
		if err := a.zapiszZnacznikBezPoczty(u.zycie, kontoId, email); err != nil {
			t.Fatalf("nie można postawić znacznika konta %q: %v", login, err)
		}
	}
	return kontoId
}

// TestRejestracjaZamknietaGdyPlatformaMaKonto: pierwsze konto powstaje, każda następna rejestracja odmawia bez zapisu i bez listu.
func TestRejestracjaZamknietaGdyPlatformaMaKonto(t *testing.T) {
	u := zmontujDrogeWejscia(t, pocztaDziala)
	zarejestrujWlasciciela(t, u)
	if ile := liczbaWierszy(t, u, `SELECT COUNT(*) FROM konto_wlasciciela`); ile != 1 {
		t.Fatalf("pusta platforma: pierwsze konto nie powstało (kont %d)", ile)
	}
	listyPrzed := len(u.poczta.Listy())

	for _, z := range []shared.AuthRegisterRequest{
		{Login: "drugi", Email: "drugi@danaco.sprawdzian", Password: hasloDrugie},
		{Login: "trzeci", Email: adresSprawdzianu, Password: hasloDrugie},
		{Login: loginSprawdzianu, Email: "czwarty@danaco.sprawdzian", Password: hasloDrugie},
	} {
		odmowa := wykonajOdmowna(t, u.rdzen, u.zycie, shared.CommandAuthRegister, z)
		if odmowa.Code != shared.ErrorCodeConflict || !strings.Contains(string(odmowa.Details), PowodKontoIstnieje) {
			t.Errorf("rejestracja %q na platformie z kontem: kod %q, szczegóły %s; oczekiwane %q z powodem %q",
				z.Login, odmowa.Code, string(odmowa.Details), shared.ErrorCodeConflict, PowodKontoIstnieje)
		}
	}
	if ile := liczbaWierszy(t, u, `SELECT COUNT(*) FROM konto_wlasciciela`); ile != 1 {
		t.Errorf("po odmówionych rejestracjach kont: %d, oczekiwane 1", ile)
	}
	if listy := len(u.poczta.Listy()); listy != listyPrzed {
		t.Errorf("odmówiona rejestracja wysłała listów: %d", listy-listyPrzed)
	}
}
