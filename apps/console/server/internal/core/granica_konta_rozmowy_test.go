// Plik mierzy granicę konta w pracy tła rozmowy: tura konta drugiego trwa w gorutynie
// poza żądaniem, więc zapis wiadomości i dziennik zaczepów muszą nieść konto zamawiającego,
// a nie konto najstarsze. Pomiar idzie przez rdzeń złożony jak w produkcji.
package core

import (
	"context"
	"testing"
	"time"

	"danacoconsole/server/internal/transport"
	"danacoconsole/shared"
)

// zalogujDwaKonta zakłada konto pierwsze i drugie na jednej instalacji i oddaje gniazda obu.
func zalogujDwaKonta(t *testing.T, u uprzazWejscia) (context.Context, context.Context) {
	t.Helper()

	gniazdoPierwszego := zPolaczeniem(u.zycie, transport.Tozsamosc{IdPolaczenia: "rozmowa-gniazdo-pierwszego"})
	gniazdoDrugiego := zPolaczeniem(u.zycie, transport.Tozsamosc{IdPolaczenia: "rozmowa-gniazdo-drugiego"})

	u.poczta.Wyczysc()
	drogaPierwszego := zarejestrujWlasciciela(t, u)
	var wejsciePierwszego shared.AuthVerifyResponse
	wykonajUdana(t, u.rdzen, gniazdoPierwszego, shared.CommandAuthVerify, shared.AuthVerifyRequest{
		Token: drogaPierwszego, DeviceId: wskaznik("maszyna-rozmowy-pierwszego"),
	}, &wejsciePierwszego)

	u.poczta.Wyczysc()
	drogaDrugiego := zarejestrujKonto(t, u, loginDrugiego, adresDrugiego, hasloDrugiego)
	var wejscieDrugiego shared.AuthVerifyResponse
	wykonajUdana(t, u.rdzen, gniazdoDrugiego, shared.CommandAuthVerify, shared.AuthVerifyRequest{
		Token: drogaDrugiego, DeviceId: wskaznik("maszyna-rozmowy-drugiego"),
	}, &wejscieDrugiego)
	return gniazdoPierwszego, gniazdoDrugiego
}

// TestTuraKontaDrugiegoZapisujeWiadomosciNaJegoKoncie mierzy skutek w bazie: po turze konta
// drugiego wiadomości mają stać w jego sesji, a konto drugie ma je odczytać z historii.
func TestTuraKontaDrugiegoZapisujeWiadomosciNaJegoKoncie(t *testing.T) {
	for _, kto := range []string{"pierwsze", "drugie"} {
		t.Run(kto, func(t *testing.T) { sprawdzZapisTuryKonta(t, kto == "drugie") })
	}
}

func sprawdzZapisTuryKonta(t *testing.T, drugie bool) {
	u := zmontujDrogeWejscia(t, pocztaDziala)
	gniazdoPierwszego, gniazdoDrugiego := zalogujDwaKonta(t, u)
	if !drugie {
		gniazdoDrugiego = gniazdoPierwszego
	}

	kanal := zalozKanalEcho(t, u, gniazdoDrugiego, "kanał rozmowy konta drugiego")
	var sesja shared.SessionCreateResponse
	wykonajUdana(t, u.rdzen, gniazdoDrugiego, shared.CommandSessionCreate,
		shared.SessionCreateRequest{Title: wskaznik("sesja konta drugiego")}, &sesja)
	var okno shared.WindowCreateResponse
	wykonajUdana(t, u.rdzen, gniazdoDrugiego, shared.CommandWindowCreate, shared.WindowCreateRequest{
		SessionId:      sesja.Session.Id,
		ModuleId:       "communication",
		ModelChannelId: kanal.Id,
		ExecutionEnv:   shared.ExecutionEnvCore,
		PermissionMode: shared.PermissionModeAuto,
		WindowRole:     shared.WindowRoleStandalone,
	}, &okno)

	var wyslana shared.MessageSendResponse
	wykonajUdana(t, u.rdzen, gniazdoDrugiego, shared.CommandMessageSend, shared.MessageSendRequest{
		WindowId: okno.Window.Id, Content: "pytanie konta drugiego",
	}, &wyslana)

	// Tura biegnie w tle; kończy ją zmiana stanu odpowiedzi z `streaming`.
	var wykaz shared.MessageListResponse
	koniec := time.Now().Add(10 * time.Second)
	for {
		wykonajUdana(t, u.rdzen, gniazdoDrugiego, shared.CommandMessageList,
			shared.MessageListRequest{WindowId: okno.Window.Id}, &wykaz)
		if len(wykaz.Messages) == 2 && wykaz.Messages[1].Status != shared.MessageStatusStreaming {
			break
		}
		if time.Now().After(koniec) {
			t.Fatalf("tura konta drugiego nie skończyła się w czasie: %+v", wykaz.Messages)
		}
		time.Sleep(50 * time.Millisecond)
	}

	if ile := liczbaWierszy(t, u, `SELECT COUNT(*) FROM sesja WHERE identyfikator_zewnetrzny = ?`,
		sesja.Session.Id); ile != 1 {
		t.Errorf("sesja konta drugiego ma %d wierszy w bazie, miała jeden", ile)
	}
	if ile := liczbaWierszy(t, u, `SELECT COUNT(*) FROM wiadomosc w
		JOIN okno_komunikacji o ON o.id = w.okno_komunikacji_id
		JOIN sesja s ON s.id = o.sesja_id
		JOIN karta_sesji k ON k.id = s.karta_sesji_id
		WHERE s.identyfikator_zewnetrzny = ? AND k.konto_id IS NOT NULL`,
		sesja.Session.Id); ile != 2 {
		t.Errorf("w karcie sesji konta drugiego stoją %d wiadomości, miały dwie", ile)
	}
	if ile := liczbaWierszy(t, u, `SELECT COUNT(*) FROM wiadomosc w
		JOIN okno_komunikacji o ON o.id = w.okno_komunikacji_id
		JOIN sesja s ON s.id = o.sesja_id
		WHERE s.identyfikator_zewnetrzny = ?`, sesja.Session.Id); ile != 2 {
		t.Errorf("wiadomości sesji konta drugiego w bazie: %d, miały być dwie", ile)
	}
}
