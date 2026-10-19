package core

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"danacoconsole/server/internal/dane"
	"danacoconsole/server/internal/store"
	"danacoconsole/shared"
)

func zlozAdapterBibliotekiDoWebhookow(t *testing.T) (*adapterBiblioteki, context.Context) {
	t.Helper()
	katalog := t.TempDir()
	sciezka := filepath.Join(katalog, "dane.sqlite")
	polozWzorzecBazy(t, sciezka)
	baza, err := store.Otworz(sciezka)
	if err != nil {
		t.Fatalf("nie można otworzyć bazy sprawdzianu: %v", err)
	}
	t.Cleanup(func() { _ = baza.Zamknij() })
	if err := baza.Migruj(); err != nil {
		t.Fatalf("migracje nie doszły do skutku: %v", err)
	}
	zycie := context.Background()
	repozytoria, err := dane.Otworz(zycie, baza)
	if err != nil {
		t.Fatalf("nie można złożyć repozytoriów: %v", err)
	}
	return nowyAdapterBiblioteki(repozytoria.Biblioteka).ZKatalogiemDanych(katalog), zycie
}

// Sekret podpisu nie wraca w odpowiedziach, a ponowny zapis bez pola sekretu
// (np. przełączenie „enabled” w oknie) go nie kasuje.
func TestSekretWebhookaNieWracaWOdpowiedziIPrzezywaZapisBezSekretu(t *testing.T) {
	a, ctx := zlozAdapterBibliotekiDoWebhookow(t)
	sekret := "tajny-podpis"
	zapis, err := a.UstawWebhook(ctx, shared.LibraryWebhookSetRequest{Webhook: shared.LibraryWebhook{
		Id: "wh-test", Url: "https://example.com/hook", Secret: &sekret, Enabled: true,
		Events: []shared.LibraryWebhookEvent{shared.LibraryWebhookEventFileAdded},
	}})
	if err != nil {
		t.Fatalf("UstawWebhook: %v", err)
	}
	if zapis.Webhook.Secret != nil {
		t.Errorf("odpowiedź set niesie sekret: %q", *zapis.Webhook.Secret)
	}
	wykaz, err := a.WykazWebhookow(ctx, shared.LibraryWebhookListRequest{})
	if err != nil || len(wykaz.Webhooks) != 1 {
		t.Fatalf("WykazWebhookow: %v, %d pozycji", err, len(wykaz.Webhooks))
	}
	if wykaz.Webhooks[0].Secret != nil {
		t.Errorf("odpowiedź list niesie sekret: %q", *wykaz.Webhooks[0].Secret)
	}

	if _, err := a.UstawWebhook(ctx, shared.LibraryWebhookSetRequest{Webhook: shared.LibraryWebhook{
		Id: "wh-test", Url: "https://example.com/hook", Enabled: false,
		Events: []shared.LibraryWebhookEvent{shared.LibraryWebhookEventFileAdded},
	}}); err != nil {
		t.Fatalf("UstawWebhook bez sekretu: %v", err)
	}
	wiersze, err := a.repozytorium.Webhooki(ctx, false)
	if err != nil || len(wiersze) != 1 {
		t.Fatalf("Webhooki: %v, %d pozycji", err, len(wiersze))
	}
	if wiersze[0].Sekret == nil || *wiersze[0].Sekret != sekret {
		t.Errorf("sekret zgubiony po zapisie bez sekretu: %v", wiersze[0].Sekret)
	}
	if wiersze[0].Czynny {
		t.Error("zapis nie wyłączył nasłuchu")
	}

	pusty := ""
	if _, err := a.UstawWebhook(ctx, shared.LibraryWebhookSetRequest{Webhook: shared.LibraryWebhook{
		Id: "wh-test", Url: "https://example.com/hook", Secret: &pusty,
		Events: []shared.LibraryWebhookEvent{shared.LibraryWebhookEventFileAdded},
	}}); err != nil {
		t.Fatalf("UstawWebhook z pustym sekretem: %v", err)
	}
	wiersze, _ = a.repozytorium.Webhooki(ctx, false)
	if wiersze[0].Sekret != nil && *wiersze[0].Sekret != "" {
		t.Errorf("pusty sekret nie skasował sekretu: %q", *wiersze[0].Sekret)
	}
}

// Zmiana Operatora zrobiona w trakcie wysyłki nie jest cofana zapisem dolotu.
func TestDolotWebhookaNieCofaZmianyOperatora(t *testing.T) {
	t.Setenv(zmiennaAdresyLokalnePobran, "1")
	a, ctx := zlozAdapterBibliotekiDoWebhookow(t)
	zdarzenia := []shared.LibraryWebhookEvent{shared.LibraryWebhookEventFileAdded}

	var serwer *httptest.Server
	serwer = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		// Operator wyłącza nasłuch, zanim wysyłka się skończy.
		if _, err := a.UstawWebhook(ctx, shared.LibraryWebhookSetRequest{Webhook: shared.LibraryWebhook{
			Id: "wh-wyscig", Url: serwer.URL, Enabled: false, Events: zdarzenia,
		}}); err != nil {
			t.Errorf("zmiana w trakcie wysyłki: %v", err)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer serwer.Close()

	if _, err := a.UstawWebhook(ctx, shared.LibraryWebhookSetRequest{Webhook: shared.LibraryWebhook{
		Id: "wh-wyscig", Url: serwer.URL, Enabled: true, Events: zdarzenia,
	}}); err != nil {
		t.Fatalf("UstawWebhook: %v", err)
	}
	migawka, err := a.repozytorium.Webhooki(ctx, true)
	if err != nil || len(migawka) != 1 {
		t.Fatalf("Webhooki: %v, %d pozycji", err, len(migawka))
	}
	a.wyslijZgloszenie(ctx, migawka[0], shared.LibraryWebhookEventFileAdded, "plik-1")

	po, err := a.repozytorium.Webhooki(ctx, false)
	if err != nil || len(po) != 1 {
		t.Fatalf("Webhooki po wysyłce: %v, %d pozycji", err, len(po))
	}
	if po[0].Czynny {
		t.Error("zapis dolotu cofnął wyłączenie nasłuchu zrobione w trakcie wysyłki")
	}
	if po[0].OstatnieZgloszenie == nil {
		t.Error("dolot nie został odnotowany")
	}
}

// Odpowiedź inna niż 2xx nie jest dolotem.
func TestOdpowiedzBledunaWebhookNieJestDolotem(t *testing.T) {
	t.Setenv(zmiennaAdresyLokalnePobran, "1")
	a, ctx := zlozAdapterBibliotekiDoWebhookow(t)
	serwer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer serwer.Close()
	if _, err := a.UstawWebhook(ctx, shared.LibraryWebhookSetRequest{Webhook: shared.LibraryWebhook{
		Id: "wh-5xx", Url: serwer.URL, Enabled: true,
		Events: []shared.LibraryWebhookEvent{shared.LibraryWebhookEventFileAdded},
	}}); err != nil {
		t.Fatalf("UstawWebhook: %v", err)
	}
	migawka, _ := a.repozytorium.Webhooki(ctx, true)
	a.wyslijZgloszenie(ctx, migawka[0], shared.LibraryWebhookEventFileAdded, "plik-1")
	po, _ := a.repozytorium.Webhooki(ctx, false)
	if po[0].OstatnieZgloszenie != nil {
		t.Error("odpowiedź 500 została odnotowana jako dolot")
	}
}
