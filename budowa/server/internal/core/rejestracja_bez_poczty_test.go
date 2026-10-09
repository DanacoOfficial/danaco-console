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
	if _, jest := znacznikWSejfie(t, u); jest {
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
	if _, jest := znacznikWSejfie(t, u); jest {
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

// zalozKontoSprzedZmiany odtwarza skutek dawnej rejestracji bez poczty tymi samymi krokami adaptera: konto, kotwica hasła, znacznik w sejfie.
func zalozKontoSprzedZmiany(t *testing.T, u uprzazWejscia) {
	t.Helper()
	repozytoria, err := dane.Otworz(u.zycie, u.baza)
	if err != nil {
		t.Fatalf("nie można otworzyć repozytoriów sprawdzianu: %v", err)
	}
	a := nowyAdapterUwierzytelnienia(repozytoria.Uwierzytelnienie).
		ZSejfem(dane.NowySejfPlikowy(u.katalog)).
		ZKontem(repozytoria.KontoWlasciciela)
	teraz := time.Now().UnixMilli()
	kontoId, err := a.konto.ZalozKonto(u.zycie, dane.KontoWlasciciela{
		Login: loginSprawdzianu, Email: adresSprawdzianu, Potwierdzone: false, Utworzono: teraz,
	})
	if err != nil {
		t.Fatalf("nie można założyć konta sprzed zmiany: %v", err)
	}
	if _, err := a.zalozMetode(u.zycie, dane.MetodaUwierzytelnienia{
		Rodzaj: shared.AuthMethodKindPassword, Etykieta: wskaznikTekstu("Hasło konta"),
		Kotwica: true, KontoId: kontoId, Utworzono: teraz,
	}, hasloPierwsze); err != nil {
		t.Fatalf("nie można założyć hasła konta sprzed zmiany: %v", err)
	}
	if err := a.zapiszZnacznikBezPoczty(u.zycie, kontoId, adresSprawdzianu); err != nil {
		t.Fatalf("nie można postawić znacznika konta sprzed zmiany: %v", err)
	}
}
