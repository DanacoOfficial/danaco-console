// Plik mierzy granicę konta na kanale modelu: dwa konta jednej instalacji,
// każde z własnym kanałem, i żadne nie widzi ani nie użyje kanału drugiego —
// ani wykazem (`channel.list`), ani wskazaniem kodu (`channel.check`,
// `channel.credential.status`, `channel.update`, `channel.remove`), ani drogą
// rejestru kanałów stojącego w pamięci rdzenia.
package core

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"danacoconsole/server/internal/dane"
	"danacoconsole/server/internal/models"
	"danacoconsole/server/internal/transport"
	"danacoconsole/shared"
)

// TestKanalModeluNalezyDoKonta mierzy skutek: po wszystkich czynnościach konta
// drugiego kanał konta pierwszego stoi nietknięty, a konto drugie ani razu nie
// dostało jego treści.
func TestKanalModeluNalezyDoKonta(t *testing.T) {
	u := zmontujDrogeWejscia(t, pocztaDziala)

	gniazdoPierwszego := zPolaczeniem(u.zycie,
		transport.Tozsamosc{IdPolaczenia: "kanal-gniazdo-pierwszego"})
	gniazdoDrugiego := zPolaczeniem(u.zycie,
		transport.Tozsamosc{IdPolaczenia: "kanal-gniazdo-drugiego"})

	u.poczta.Wyczysc()
	drogaPierwszego := zarejestrujWlasciciela(t, u)
	var wejsciePierwszego shared.AuthVerifyResponse
	wykonajUdana(t, u.rdzen, gniazdoPierwszego, shared.CommandAuthVerify, shared.AuthVerifyRequest{
		Token: drogaPierwszego, DeviceId: wskaznik("maszyna-pierwszego-kanalu"),
	}, &wejsciePierwszego)

	u.poczta.Wyczysc()
	drogaDrugiego := zarejestrujKonto(t, u, loginDrugiego, adresDrugiego, hasloDrugiego)
	var wejscieDrugiego shared.AuthVerifyResponse
	wykonajUdana(t, u.rdzen, gniazdoDrugiego, shared.CommandAuthVerify, shared.AuthVerifyRequest{
		Token: drogaDrugiego, DeviceId: wskaznik("maszyna-drugiego-kanalu"),
	}, &wejscieDrugiego)

	kanalPierwszego := zalozKanalEcho(t, u, gniazdoPierwszego, "kanał konta pierwszego")
	kanalDrugiego := zalozKanalEcho(t, u, gniazdoDrugiego, "kanał konta drugiego")

	// ── wykaz kanałów ────────────────────────────────────────────────────────

	wykazPierwszego := kodyKanalow(t, u, gniazdoPierwszego)
	if !kodJest(wykazPierwszego, kanalPierwszego.Id) {
		t.Fatalf("wykaz konta pierwszego nie niesie jego własnego kanału %q: %v",
			kanalPierwszego.Id, wykazPierwszego)
	}
	if kodJest(wykazPierwszego, kanalDrugiego.Id) {
		t.Errorf("wykaz konta pierwszego niesie kanał konta drugiego %q — po tym kodzie sięga"+
			" się cudzego poświadczenia: %v", kanalDrugiego.Id, wykazPierwszego)
	}

	wykazDrugiego := kodyKanalow(t, u, gniazdoDrugiego)
	if kodJest(wykazDrugiego, kanalPierwszego.Id) {
		t.Errorf("wykaz konta drugiego niesie kanał konta pierwszego %q: %v",
			kanalPierwszego.Id, wykazDrugiego)
	}
	// Konto drugie widzi wyłącznie swój kanał: zaczyn instalacji należy do konta
	// najstarszego, więc do wykazu konta młodszego nie wchodzi.
	if len(wykazDrugiego) != 1 || wykazDrugiego[0] != kanalDrugiego.Id {
		t.Errorf("wykaz konta drugiego miał nieść wyłącznie kanał %q, a niesie: %v",
			kanalDrugiego.Id, wykazDrugiego)
	}

	// ── wskazanie cudzego kodu w komendach rodziny channel.* ─────────────────

	var sprawdzenieWlasne shared.ChannelCheckResponse
	wykonajUdana(t, u.rdzen, gniazdoPierwszego, shared.CommandChannelCheck,
		shared.ChannelCheckRequest{ChannelId: kanalPierwszego.Id}, &sprawdzenieWlasne)
	if !sprawdzenieWlasne.Reachable {
		t.Fatalf("kanał konta pierwszego nie odpowiedział własnemu kontu (%s) —"+
			" sprawdzian mierzyłby kanał zepsuty, nie granicę konta",
			wartoscTekstu(sprawdzenieWlasne.Detail))
	}

	var sprawdzenieCudze shared.ChannelCheckResponse
	wykonajUdana(t, u.rdzen, gniazdoDrugiego, shared.CommandChannelCheck,
		shared.ChannelCheckRequest{ChannelId: kanalPierwszego.Id}, &sprawdzenieCudze)
	if sprawdzenieCudze.Reachable {
		t.Error("konto drugie sprawdziło kanał konta pierwszego — sprawdzenie jedzie" +
			" prawdziwym wywołaniem, więc cudze poświadczenie poszło w świat")
	}

	odmowa := wykonajOdmowna(t, u.rdzen, gniazdoDrugiego, shared.CommandChannelCredentialStatus,
		shared.ChannelCredentialStatusRequest{ChannelId: kanalPierwszego.Id})
	if odmowa.Code != shared.ErrorCodeNotFound {
		t.Errorf("pytanie konta drugiego o poświadczenie kanału konta pierwszego odmówiło"+
			" kodem %q, oczekiwany %q", odmowa.Code, shared.ErrorCodeNotFound)
	}

	wykonajOdmowna(t, u.rdzen, gniazdoDrugiego, shared.CommandChannelUpdate,
		shared.ChannelUpdateRequest{
			ChannelId: kanalPierwszego.Id, Name: wskaznik("przejęty przez konto drugie"),
		})
	wykonajOdmowna(t, u.rdzen, gniazdoDrugiego, shared.CommandChannelRemove,
		shared.ChannelRemoveRequest{ChannelId: kanalPierwszego.Id})

	// ── rejestr kanałów w pamięci rdzenia ────────────────────────────────────

	zadaniePierwszego := dane.ZKontemOperatora(u.zycie, idKonta(t, u, loginSprawdzianu))
	zadanieDrugiego := dane.ZKontemOperatora(u.zycie, idKonta(t, u, loginDrugiego))

	if _, jest := u.rdzen.kanaly.Kanal(zadaniePierwszego, kanalPierwszego.Id); !jest {
		t.Fatal("rejestr nie wydał kontu pierwszemu jego własnego kanału —" +
			" sprawdzian mierzyłby brak kanału, nie granicę konta")
	}
	if _, jest := u.rdzen.kanaly.Kanal(zadanieDrugiego, kanalPierwszego.Id); jest {
		t.Error("rejestr kanałów w pamięci wydał kontu drugiemu kanał konta pierwszego —" +
			" warunek konta w SQL nie domyka granicy, dopóki obok stoi druga droga do kanału")
	}

	trescWlasna, err := wywolajKanal(u, zadaniePierwszego, kanalPierwszego.Id)
	if err != nil || strings.TrimSpace(trescWlasna) == "" {
		t.Fatalf("kanał konta pierwszego nie odpowiedział własnemu kontu (treść %q, błąd %v)",
			trescWlasna, err)
	}
	trescCudza, err := wywolajKanal(u, zadanieDrugiego, kanalPierwszego.Id)
	if err == nil {
		t.Error("konto drugie wywołało kanał konta pierwszego przez rejestr rdzenia")
	}
	if strings.TrimSpace(trescCudza) != "" {
		t.Errorf("kanał konta pierwszego oddał treść kontu drugiemu: %q", trescCudza)
	}

	// ── skutek końcowy ───────────────────────────────────────────────────────

	if ile := liczbaWierszy(t, u,
		`SELECT COUNT(*) FROM kanal_modelu WHERE kod = ? AND nazwa = ?`,
		kanalPierwszego.Id, kanalPierwszego.Name); ile != 1 {
		t.Errorf("kanał konta pierwszego nie stoi w bazie pod swoją nazwą (wierszy: %d) —"+
			" czynności konta drugiego go tknęły", ile)
	}
}

// zalozKanalEcho zakłada kanał modelu z gniazda wskazanego konta. Adapter echo
// odpowiada bez sieci i bez dostawcy, więc sprawdzian mierzy granicę konta,
// a nie łącze.
func zalozKanalEcho(t *testing.T, u testRunnerWejscia, gniazdo context.Context,
	nazwa string) shared.Channel {

	t.Helper()

	var odpowiedz shared.ChannelAddResponse
	wykonajUdana(t, u.rdzen, gniazdo, shared.CommandChannelAdd, shared.ChannelAddRequest{
		Name:   nazwa,
		Kind:   "api",
		Model:  wskaznik("model-sprawdzianu"),
		Config: json.RawMessage(`{"adapter":"echo"}`),
	}, &odpowiedz)
	if strings.TrimSpace(odpowiedz.Channel.Id) == "" {
		t.Fatalf("kanał %q powstał bez kodu", nazwa)
	}
	return odpowiedz.Channel
}

// kodyKanalow oddaje kody z wykazu `channel.list` wykonanego z gniazda konta.
func kodyKanalow(t *testing.T, u testRunnerWejscia, gniazdo context.Context) []string {
	t.Helper()

	var wykaz shared.ChannelListResponse
	wykonajUdana(t, u.rdzen, gniazdo, shared.CommandChannelList,
		shared.ChannelListRequest{}, &wykaz)
	kody := make([]string, 0, len(wykaz.Channels))
	for _, kanal := range wykaz.Channels {
		kody = append(kody, kanal.Id)
	}
	return kody
}

func kodJest(kody []string, szukany string) bool {
	for _, kod := range kody {
		if kod == szukany {
			return true
		}
	}
	return false
}

// wywolajKanal woła kanał wprost przez rejestr rdzenia — drugą drogą do tych
// samych danych, obok zapytań warstwy dane — i oddaje zebraną treść odpowiedzi.
func wywolajKanal(u testRunnerWejscia, zadanie context.Context, kod string) (string, error) {
	var zebrana strings.Builder
	ujscie := models.UjscieFunkcji(func(_ context.Context, f models.Fragment) error {
		if f.Kind == shared.ChunkKindText {
			zebrana.WriteString(models.TrescFragmentu(f))
		}
		return nil
	})
	err := u.rdzen.kanaly.Wyslij(zadanie, models.Zapytanie{
		Wiadomosc: "granica-konta-kanalu", Tresc: "ping", Kanal: kod,
	}, ujscie)
	return zebrana.String(), err
}

// idKonta czyta identyfikator konta spod loginu — tę samą wartość, którą bramka
// wkłada do kontekstu żądania po rozpoznaniu sesji.
func idKonta(t *testing.T, u testRunnerWejscia, login string) int64 {
	t.Helper()

	var id int64
	err := u.baza.DB.QueryRowContext(u.zycie,
		`SELECT id FROM konto_wlasciciela WHERE login = ?`, login).Scan(&id)
	if err != nil {
		t.Fatalf("nie można odczytać konta %q: %v", login, err)
	}
	return id
}
