package core

import (
	"io"
	"mime/quotedprintable"
	"regexp"
	"strings"
	"testing"

	"danacoconsole/server/internal/transport"
	"danacoconsole/shared"
)

// Zmiana adresu uwierzytelniającego prowadzona całą drogą: zamówienie wysyła parę
// listów (kod na adres nowy, ostrzeżenie z drogą wycofania na dotychczasowy),
// kod domyka zmianę, a droga z listu ostrzegawczego ją wycofuje bez sesji.
// Funkcja nie miała dotąd żadnego sprawdzianu na prawdziwej bazie.

const adresNowySprawdzianu = "nowy-adres@danaco.sprawdzian"

var wzorzecDrogiWycofania = regexp.MustCompile(`droga=([A-Za-z0-9_\-]+)`)

func rozkodowanyList(t *testing.T, list listOdebrany) string {
	t.Helper()
	rozkodowany, err := io.ReadAll(quotedprintable.NewReader(strings.NewReader(list.Dokument)))
	if err != nil {
		return list.Dokument
	}
	return string(rozkodowany)
}

func listDo(t *testing.T, u testRunnerWejscia, adres string) listOdebrany {
	t.Helper()
	for _, list := range u.poczta.Listy() {
		if list.Odbiorca == adres {
			return list
		}
	}
	t.Fatalf("żaden list nie poszedł na %q", adres)
	return listOdebrany{}
}

func TestZmianaAdresu_KodDomykaZmiane_DrogaWycofujeBezSesji(t *testing.T) {
	u := zmontujDrogeWejscia(t, pocztaDziala)
	gniazdo := zPolaczeniem(u.zycie, transport.Tozsamosc{IdPolaczenia: "gniazdo-zmiany-adresu"})

	u.poczta.Wyczysc()
	droga := zarejestrujWlasciciela(t, u)
	var wejscie shared.AuthVerifyResponse
	wykonajUdana(t, u.rdzen, gniazdo, shared.CommandAuthVerify, shared.AuthVerifyRequest{
		Token: droga, DeviceId: wskaznik("maszyna-zmiany-adresu"),
	}, &wejscie)

	// Hasło bieżące jest wymogiem czynności.
	wykonajOdmowna(t, u.rdzen, gniazdo, shared.CommandAuthEmailChangeStart, shared.AuthEmailChangeStartRequest{
		NewEmail: adresNowySprawdzianu, CurrentPassword: "zle-haslo",
	})

	// ── zmiana domknięta kodem ───────────────────────────────────────────────
	u.poczta.Wyczysc()
	var start shared.AuthEmailChangeStartResponse
	wykonajUdana(t, u.rdzen, gniazdo, shared.CommandAuthEmailChangeStart, shared.AuthEmailChangeStartRequest{
		NewEmail: adresNowySprawdzianu, CurrentPassword: hasloPierwsze,
	}, &start)
	if !start.Sent {
		t.Fatal("zamówienie zmiany adresu oddało stan udany i sent=false naraz")
	}
	if ile := len(u.poczta.Listy()); ile != 2 {
		t.Fatalf("para listów: wyszło %d", ile)
	}
	kod := drogaZListu(t, listDo(t, u, adresNowySprawdzianu))

	wykonajOdmowna(t, u.rdzen, gniazdo, shared.CommandAuthEmailChangeConfirm,
		shared.AuthEmailChangeConfirmRequest{Code: "000000"})
	var potwierdzenie shared.AuthEmailChangeConfirmResponse
	wykonajUdana(t, u.rdzen, gniazdo, shared.CommandAuthEmailChangeConfirm,
		shared.AuthEmailChangeConfirmRequest{Code: kod}, &potwierdzenie)
	if !potwierdzenie.Changed || potwierdzenie.Email != adresNowySprawdzianu {
		t.Fatalf("potwierdzenie: %+v", potwierdzenie)
	}
	if ile := liczbaWierszy(t, u, `SELECT COUNT(*) FROM konto_wlasciciela WHERE email = ?`,
		adresNowySprawdzianu); ile != 1 {
		t.Errorf("konto nie przeszło na nowy adres (wierszy z adresem: %d)", ile)
	}

	// ── zmiana wycofana drogą z listu ostrzegawczego, bez sesji ─────────────
	u.poczta.Wyczysc()
	wykonajUdana(t, u.rdzen, gniazdo, shared.CommandAuthEmailChangeStart, shared.AuthEmailChangeStartRequest{
		NewEmail: adresSprawdzianu, CurrentPassword: hasloPierwsze,
	}, &start)
	kodDrugi := drogaZListu(t, listDo(t, u, adresSprawdzianu))
	ostrzezenie := rozkodowanyList(t, listDo(t, u, adresNowySprawdzianu))
	trafienie := wzorzecDrogiWycofania.FindStringSubmatch(ostrzezenie)
	if trafienie == nil {
		t.Fatalf("list ostrzegawczy nie niesie drogi wycofania:\n%s", ostrzezenie)
	}

	var wycofanie shared.AuthEmailChangeRevokeResponse
	wykonajUdana(t, u.rdzen, u.zycie, shared.CommandAuthEmailChangeRevoke,
		shared.AuthEmailChangeRevokeRequest{Token: trafienie[1]}, &wycofanie)
	if !wycofanie.Revoked {
		t.Fatal("droga z listu ostrzegawczego nie wycofała zmiany")
	}
	// Kod z wycofanej zmiany nie domyka niczego, a konto zostaje przy adresie dotychczasowym.
	wykonajOdmowna(t, u.rdzen, gniazdo, shared.CommandAuthEmailChangeConfirm,
		shared.AuthEmailChangeConfirmRequest{Code: kodDrugi})
	if ile := liczbaWierszy(t, u, `SELECT COUNT(*) FROM konto_wlasciciela WHERE email = ?`,
		adresNowySprawdzianu); ile != 1 {
		t.Errorf("wycofana zmiana przeniosła konto (wierszy z adresem: %d)", ile)
	}
	var drugieWycofanie shared.AuthEmailChangeRevokeResponse
	wykonajUdana(t, u.rdzen, u.zycie, shared.CommandAuthEmailChangeRevoke,
		shared.AuthEmailChangeRevokeRequest{Token: trafienie[1]}, &drugieWycofanie)
	if drugieWycofanie.Revoked {
		t.Error("ta sama droga wycofania zadziałała dwa razy")
	}
}
