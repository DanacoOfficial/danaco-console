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
func zalogujDwaKonta(t *testing.T, u testRunnerWejscia) (context.Context, context.Context) {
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

// TestKontoDrugieNieSiegaSesjiIOknaKontaPierwszego mierzy skutek: sesja i okno konta
// pierwszego nie odpowiadają kontu drugiemu na komendy z ich identyfikatorem — ani odczytem
// rozmowy, ani zamknięciem sesji, ani zmianą okna — i zostają nietknięte.
func TestKontoDrugieNieSiegaSesjiIOknaKontaPierwszego(t *testing.T) {
	u := zmontujDrogeWejscia(t, pocztaDziala)
	gniazdoPierwszego, gniazdoDrugiego := zalogujDwaKonta(t, u)

	kanal := zalozKanalEcho(t, u, gniazdoPierwszego, "kanał konta pierwszego")
	var sesja shared.SessionCreateResponse
	wykonajUdana(t, u.rdzen, gniazdoPierwszego, shared.CommandSessionCreate,
		shared.SessionCreateRequest{Title: wskaznik("sesja konta pierwszego")}, &sesja)
	var okno shared.WindowCreateResponse
	wykonajUdana(t, u.rdzen, gniazdoPierwszego, shared.CommandWindowCreate, shared.WindowCreateRequest{
		SessionId:      sesja.Session.Id,
		ModuleId:       "communication",
		ModelChannelId: kanal.Id,
		ExecutionEnv:   shared.ExecutionEnvCore,
		PermissionMode: shared.PermissionModeAuto,
		WindowRole:     shared.WindowRoleStandalone,
	}, &okno)

	odmowa := wykonajOdmowna(t, u.rdzen, gniazdoDrugiego, shared.CommandMessageList,
		shared.MessageListRequest{WindowId: okno.Window.Id})
	if odmowa.Code != shared.ErrorCodeNotFound {
		t.Errorf("odczyt rozmowy cudzego okna odmówił kodem %q, miał not_found", odmowa.Code)
	}
	wykonajOdmowna(t, u.rdzen, gniazdoDrugiego, shared.CommandSessionClose,
		shared.SessionCloseRequest{SessionId: sesja.Session.Id})
	wykonajOdmowna(t, u.rdzen, gniazdoDrugiego, shared.CommandWindowUpdate,
		shared.WindowUpdateRequest{WindowId: okno.Window.Id, WorkingDirs: []string{t.TempDir()}})

	// Sesja konta pierwszego ma dalej być czynna, a konto pierwsze ma dalej do niej sięgać.
	var wykaz shared.SessionListResponse
	wykonajUdana(t, u.rdzen, gniazdoPierwszego, shared.CommandSessionList,
		shared.SessionListRequest{}, &wykaz)
	if len(wykaz.Sessions) != 1 || wykaz.Sessions[0].Status != shared.SessionStatusActive {
		t.Errorf("sesja konta pierwszego po próbach konta drugiego: %+v", wykaz.Sessions)
	}
	wykonajUdana(t, u.rdzen, gniazdoPierwszego, shared.CommandMessageList,
		shared.MessageListRequest{WindowId: okno.Window.Id}, nil)
}

// TestModelKontaDrugiegoPracujeNaJegoKoncie mierzy skutek: połączenie serwera narzędzi okna konta
// drugiego, które bramki logowania nie przechodzi, widzi sesje konta drugiego, nie pierwszego,
// i nie sięga okna konta pierwszego.
func TestModelKontaDrugiegoPracujeNaJegoKoncie(t *testing.T) {
	u := zmontujDrogeWejscia(t, pocztaDziala)
	gniazdoPierwszego, gniazdoDrugiego := zalogujDwaKonta(t, u)

	zalozSesjeZOknem := func(gniazdo context.Context, tytul string) (shared.Session, shared.Window) {
		kanal := zalozKanalEcho(t, u, gniazdo, "kanał "+tytul)
		var sesja shared.SessionCreateResponse
		wykonajUdana(t, u.rdzen, gniazdo, shared.CommandSessionCreate,
			shared.SessionCreateRequest{Title: wskaznik(tytul)}, &sesja)
		var okno shared.WindowCreateResponse
		wykonajUdana(t, u.rdzen, gniazdo, shared.CommandWindowCreate, shared.WindowCreateRequest{
			SessionId:      sesja.Session.Id,
			ModuleId:       "communication",
			ModelChannelId: kanal.Id,
			ExecutionEnv:   shared.ExecutionEnvCore,
			PermissionMode: shared.PermissionModeAuto,
			WindowRole:     shared.WindowRoleStandalone,
		}, &okno)
		return sesja.Session, okno.Window
	}
	sesjaPierwszego, oknoPierwszego := zalozSesjeZOknem(gniazdoPierwszego, "sesja konta pierwszego")
	sesjaDrugiego, oknoDrugiego := zalozSesjeZOknem(gniazdoDrugiego, "sesja konta drugiego")

	// Serwer narzędzi modelu łączy się z poświadczeniem i oknem, któremu służy.
	narzedzia := zPolaczeniem(u.zycie, transport.Tozsamosc{
		IdPolaczenia: "narzedzia-okna-drugiego", Rodzaj: transport.RodzajNarzedzi,
		PoswiadczenieSprawdzone: true, IdOkna: oknoDrugiego.Id,
	})

	var wykaz shared.SessionListResponse
	wykonajUdana(t, u.rdzen, narzedzia, shared.CommandSessionList, shared.SessionListRequest{}, &wykaz)
	if len(wykaz.Sessions) != 1 || wykaz.Sessions[0].Id != sesjaDrugiego.Id {
		t.Errorf("model okna konta drugiego dostał wykaz sesji %+v zamiast samej sesji %q",
			wykaz.Sessions, sesjaDrugiego.Id)
	}
	wykonajOdmowna(t, u.rdzen, narzedzia, shared.CommandMessageList,
		shared.MessageListRequest{WindowId: oknoPierwszego.Id})
	wykonajOdmowna(t, u.rdzen, narzedzia, shared.CommandSessionClose,
		shared.SessionCloseRequest{SessionId: sesjaPierwszego.Id})
}

// TestTerminalKontaDrugiegoNieWidziProcesowKontaPierwszego mierzy skutek: rejestr kart i procesów
// terminala jest jeden na rdzeń, ale proces konta pierwszego, jego wyjście i karta nie pokazują się
// kontu drugiemu — ani wykazem, ani strumieniem wyjścia, ani zakończeniem po identyfikatorze.
func TestTerminalKontaDrugiegoNieWidziProcesowKontaPierwszego(t *testing.T) {
	u := zmontujDrogeWejscia(t, pocztaDziala)
	gniazdoPierwszego, gniazdoDrugiego := zalogujDwaKonta(t, u)

	katalogPierwszego, katalogDrugiego := t.TempDir(), t.TempDir()
	oknoPierwszego := oknoTerminalaSprawdzianu(t, u.rdzen, gniazdoPierwszego, katalogPierwszego)
	oknoDrugiego := oknoTerminalaSprawdzianu(t, u.rdzen, gniazdoDrugiego, katalogDrugiego)
	kartaPierwszego := kartaSprawdzianu(t, u.rdzen, gniazdoPierwszego, oknoPierwszego, katalogPierwszego)

	var uruchomiony shared.TerminalCommandExecResponse
	wykonajUdana(t, u.rdzen, gniazdoPierwszego, shared.CommandTerminalCommandExec,
		shared.TerminalCommandExecRequest{
			SessionId: kartaPierwszego,
			Command:   "echo tajne-konta-pierwszego; sleep 30",
		}, &uruchomiony)
	proces := uruchomiony.Process.Id
	defer func() {
		_ = wykonajKomende(t, u.rdzen, gniazdoPierwszego, shared.CommandTerminalProcessKill,
			shared.TerminalProcessKillRequest{ProcessId: proces, Force: wskaznik(true)})
	}()

	// Konto pierwsze widzi swoje wyjście — bez tego sprawdzian mierzyłby pustkę, nie granicę.
	koniec := time.Now().Add(10 * time.Second)
	for {
		var strumien shared.TerminalOutputStreamResponse
		wykonajUdana(t, u.rdzen, gniazdoPierwszego, shared.CommandTerminalOutputStream,
			shared.TerminalOutputStreamRequest{}, &strumien)
		if len(strumien.Lines) > 0 {
			break
		}
		if time.Now().After(koniec) {
			t.Fatal("konto pierwsze nie dostało wyjścia własnego procesu")
		}
		time.Sleep(50 * time.Millisecond)
	}

	var wykaz shared.TerminalProcessListResponse
	wykonajUdana(t, u.rdzen, gniazdoDrugiego, shared.CommandTerminalProcessList,
		shared.TerminalProcessListRequest{}, &wykaz)
	if len(wykaz.Processes) != 0 {
		t.Errorf("konto drugie widzi %d procesów konta pierwszego: %+v", len(wykaz.Processes), wykaz.Processes)
	}
	var karty shared.TerminalSessionListResponse
	wykonajUdana(t, u.rdzen, gniazdoDrugiego, shared.CommandTerminalSessionList,
		shared.TerminalSessionListRequest{}, &karty)
	if len(karty.Sessions) != 0 {
		t.Errorf("konto drugie widzi %d kart konta pierwszego", len(karty.Sessions))
	}
	var strumien shared.TerminalOutputStreamResponse
	wykonajUdana(t, u.rdzen, gniazdoDrugiego, shared.CommandTerminalOutputStream,
		shared.TerminalOutputStreamRequest{WindowId: wskaznik(oknoDrugiego)}, &strumien)
	if len(strumien.Lines) != 0 {
		t.Errorf("konto drugie dostało %d wierszy wyjścia konta pierwszego: %+v", len(strumien.Lines), strumien.Lines)
	}
	wykonajOdmowna(t, u.rdzen, gniazdoDrugiego, shared.CommandTerminalProcessKill,
		shared.TerminalProcessKillRequest{ProcessId: proces, Force: wskaznik(true)})
	wykonajOdmowna(t, u.rdzen, gniazdoDrugiego, shared.CommandTerminalOutputRead,
		shared.TerminalOutputReadRequest{ProcessId: proces})
	wykonajOdmowna(t, u.rdzen, gniazdoDrugiego, shared.CommandTerminalCommandExec,
		shared.TerminalCommandExecRequest{SessionId: kartaPierwszego, Command: "echo cudza-karta"})

	// Proces konta pierwszego dalej biegnie, a konto pierwsze dalej go widzi.
	var wlasne shared.TerminalProcessListResponse
	wykonajUdana(t, u.rdzen, gniazdoPierwszego, shared.CommandTerminalProcessList,
		shared.TerminalProcessListRequest{}, &wlasne)
	if len(wlasne.Processes) != 1 || wlasne.Processes[0].Status != shared.TerminalProcessStatusRunning {
		t.Errorf("proces konta pierwszego po próbach konta drugiego: %+v", wlasne.Processes)
	}
}
