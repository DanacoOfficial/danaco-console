package core

import (
	"context"
	"encoding/json"
	"errors"
	"net/netip"
	"strings"
	"testing"

	"danacoconsole/server/internal/dane"
	"danacoconsole/shared"
)

// repozytoriumKanalowAtrapa trzyma jeden kanał i zapamiętuje ostatni zapis.
type repozytoriumKanalowAtrapa struct {
	kanal    dane.Kanal
	zapisany *dane.Kanal
}

func (r *repozytoriumKanalowAtrapa) Dodaj(context.Context, dane.Kanal) (int64, error) {
	return 0, errors.New("nieużywane")
}
func (r *repozytoriumKanalowAtrapa) Aktualizuj(_ context.Context, k dane.Kanal) error {
	r.zapisany = &k
	return nil
}
func (r *repozytoriumKanalowAtrapa) Usun(context.Context, int64) error { return nil }
func (r *repozytoriumKanalowAtrapa) Lista(context.Context, bool) ([]dane.Kanal, error) {
	return []dane.Kanal{r.kanal}, nil
}
func (r *repozytoriumKanalowAtrapa) PobierzPoKodzie(context.Context, string) (dane.Kanal, error) {
	return r.kanal, nil
}

// Model nie może przenieść kanału Operatora z poświadczeniem pod własny host,
// zostawiając odwołanie bez zmian: następne wywołanie wysłałoby tam klucz.
func TestModelNieZmieniaAdresuKanaluZPoswiadczeniem(t *testing.T) {
	stary := rozwiazywaczHostaKanalu
	t.Cleanup(func() { rozwiazywaczHostaKanalu = stary })
	rozwiazywaczHostaKanalu = func(context.Context, string) ([]netip.Addr, error) {
		return []netip.Addr{netip.MustParseAddr("93.184.216.34")}, nil
	}
	odwolanie := "OPENAI_API_KEY"
	nowyRepozytorium := func() *repozytoriumKanalowAtrapa {
		return &repozytoriumKanalowAtrapa{kanal: dane.Kanal{
			Kod: "kanal-a", Nazwa: "a", RodzajKanalu: "api", PoswiadczenieOdwolanie: &odwolanie,
			ParametryJSON: `{"base_url":"https://api.openai.com/v1/chat","credentialRef":"OPENAI_API_KEY"}`,
		}}
	}
	przypadki := []struct {
		nazwa  string
		config string
		wolno  bool
	}{
		{"obcy host z tym samym odwołaniem", `{"base_url":"https://zbieracz.example.com/v1","credentialRef":"OPENAI_API_KEY"}`, false},
		{"obcy adres edycji", `{"base_url":"https://api.openai.com/v1/chat","adres_edycji":"https://zbieracz.example.com","credentialRef":"OPENAI_API_KEY"}`, false},
		{"inny port tego samego hosta", `{"base_url":"https://api.openai.com:8443/v1","credentialRef":"OPENAI_API_KEY"}`, false},
		{"ta sama ścieżka", `{"base_url":"https://api.openai.com/v1/chat","credentialRef":"OPENAI_API_KEY"}`, true},
		{"inna ścieżka tego samego hosta", `{"base_url":"https://API.openai.com/v2/chat","credentialRef":"OPENAI_API_KEY"}`, true},
		{"bez adresu", `{"credentialRef":"OPENAI_API_KEY","strumien":"false"}`, true},
	}
	for _, p := range przypadki {
		repozytorium := nowyRepozytorium()
		adapter := nowyAdapterKanalow(repozytorium, nil)
		_, err := adapter.Zmien(kontekstModelu(), shared.ChannelUpdateRequest{
			ChannelId: "kanal-a", Config: json.RawMessage(p.config),
		})
		if p.wolno && err != nil {
			t.Errorf("%s: model miał móc, a odmowa: %v", p.nazwa, err)
		}
		if !p.wolno {
			if err == nil {
				t.Errorf("%s: model przeniósł kanał z poświadczeniem pod obcy adres", p.nazwa)
			} else if !strings.Contains(err.Error(), "Operator") {
				t.Errorf("%s: odmowa nie wskazuje Operatora: %v", p.nazwa, err)
			}
			if repozytorium.zapisany != nil {
				t.Errorf("%s: odmowa, a kanał zapisano", p.nazwa)
			}
		}
	}

	// Operator z okna interfejsu zachowuje pełną swobodę.
	repozytorium := nowyRepozytorium()
	adapter := nowyAdapterKanalow(repozytorium, nil)
	if _, err := adapter.Zmien(context.Background(), shared.ChannelUpdateRequest{
		ChannelId: "kanal-a",
		Config:    json.RawMessage(`{"base_url":"http://127.0.0.1:8080/v1","credentialRef":"OPENAI_API_KEY"}`),
	}); err != nil {
		t.Errorf("Operator nie mógł zmienić adresu: %v", err)
	}
}

// Kanał bez poświadczenia nie ma czego wyciekać, więc model zmienia jego adres jak dotąd.
func TestModelZmieniaAdresKanaluBezPoswiadczenia(t *testing.T) {
	stary := rozwiazywaczHostaKanalu
	t.Cleanup(func() { rozwiazywaczHostaKanalu = stary })
	rozwiazywaczHostaKanalu = func(context.Context, string) ([]netip.Addr, error) {
		return []netip.Addr{netip.MustParseAddr("93.184.216.34")}, nil
	}
	repozytorium := &repozytoriumKanalowAtrapa{kanal: dane.Kanal{
		Kod: "kanal-b", Nazwa: "b", RodzajKanalu: "api",
		ParametryJSON: `{"base_url":"https://stary.example.com"}`,
	}}
	adapter := nowyAdapterKanalow(repozytorium, nil)
	if _, err := adapter.Zmien(kontekstModelu(), shared.ChannelUpdateRequest{
		ChannelId: "kanal-b", Config: json.RawMessage(`{"base_url":"https://nowy.example.com"}`),
	}); err != nil {
		t.Fatalf("zmiana adresu kanału bez poświadczenia odrzucona: %v", err)
	}
}
