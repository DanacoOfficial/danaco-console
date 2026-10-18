package core

import (
	"context"
	"encoding/json"
	"errors"
	"net/netip"
	"strings"
	"testing"

	"danacoconsole/server/internal/transport"
	"danacoconsole/shared"
)

func kontekstModelu() context.Context {
	return context.WithValue(context.Background(), kluczPolaczenia, transport.Tozsamosc{
		IdPolaczenia: "g", Rodzaj: transport.RodzajNarzedzi, PoswiadczenieSprawdzone: true,
	})
}

func TestKanalModeluOdrzucaNiebezpiecznaKonfiguracje(t *testing.T) {
	stary := rozwiazywaczHostaKanalu
	t.Cleanup(func() { rozwiazywaczHostaKanalu = stary })
	rozwiazywaczHostaKanalu = func(_ context.Context, host string) ([]netip.Addr, error) {
		switch host {
		case "api.example.com":
			return []netip.Addr{netip.MustParseAddr("93.184.216.34")}, nil
		case "rebind.example.com":
			return []netip.Addr{netip.MustParseAddr("93.184.216.34"), netip.MustParseAddr("127.0.0.1")}, nil
		}
		return nil, errors.New("nieznany host")
	}
	przypadki := []struct {
		nazwa  string
		config string
		wolno  bool
	}{
		{"publiczny https", `{"base_url":"https://api.example.com/v1"}`, true},
		{"publiczny IP", `{"base_url":"https://93.184.216.34/v1"}`, true},
		{"sejf kanału", `{"base_url":"https://api.example.com","credentialRef":"sejf:kanal-a"}`, true},
		{"http", `{"base_url":"http://api.example.com"}`, false},
		{"loopback IP", `{"base_url":"https://127.0.0.1:8080"}`, false},
		{"loopback IPv6", `{"base_url":"https://[::1]/"}`, false},
		{"metadane chmury", `{"base_url":"https://169.254.169.254/latest"}`, false},
		{"sieć prywatna", `{"base_url":"https://10.0.0.5"}`, false},
		{"IPv4 w IPv6", `{"base_url":"https://[::ffff:127.0.0.1]/"}`, false},
		{"localhost", `{"base_url":"https://localhost"}`, false},
		{"rebinding DNS", `{"base_url":"https://rebind.example.com"}`, false},
		{"host nierozwiązywalny", `{"base_url":"https://brak.example.com"}`, false},
		{"dane w adresie", `{"base_url":"https://u:p@api.example.com"}`, false},
		{"adres edycji", `{"base_url":"https://api.example.com","adres_edycji":"https://10.1.1.1"}`, false},
		{"zmienna środowiskowa", `{"base_url":"https://api.example.com","credentialRef":"DANACO_ENCRYPTION_KEY"}`, false},
		{"cudzy wpis sejfu", `{"base_url":"https://api.example.com","credentialRef":"sejf:konto-1"}`, false},
		{"program", `{"program":"/bin/sh"}`, false},
		{"sila", `{"sila":9}`, false},
		{"doradca", `{"doradca":true}`, false},
	}
	for _, p := range przypadki {
		err := sprawdzParametryKanaluModelu(context.Background(), json.RawMessage(p.config), "")
		if p.wolno && err != nil {
			t.Errorf("%s: model miał móc, a odmowa: %v", p.nazwa, err)
		}
		if !p.wolno && err == nil {
			t.Errorf("%s: model nie powinien móc zapisać %s", p.nazwa, p.config)
		}
	}
	// Niezmienione odwołanie Operatora (zmienna środowiskowa) nie jest zmianą modelu.
	if err := sprawdzParametryKanaluModelu(context.Background(),
		json.RawMessage(`{"credentialRef":"MOJ_KLUCZ"}`), "MOJ_KLUCZ"); err != nil {
		t.Errorf("powtórzenie istniejącego odwołania odrzucone: %v", err)
	}
}

func TestDodajKanalZNarzedziOdrzucaSSRF(t *testing.T) {
	a := nowyAdapterKanalow(nil, nil)
	z := shared.ChannelAddRequest{Name: "x", Kind: "api",
		Config: json.RawMessage(`{"base_url":"https://127.0.0.1:9999"}`)}
	_, err := a.Dodaj(kontekstModelu(), z)
	if err == nil || !strings.Contains(err.Error(), "base_url") {
		t.Fatalf("model założył kanał na loopback, err=%v", err)
	}
}

func TestOperatorBezGniazdaNarzedziNieJestModelem(t *testing.T) {
	if zNarzedzi(context.Background()) {
		t.Fatal("kontekst bez gniazda narzędzi uznany za model")
	}
	if !zNarzedzi(kontekstModelu()) {
		t.Fatal("gniazdo narzędzi z poświadczeniem nieuznane za model")
	}
}

func TestKluczProgramuTylkoOperatora(t *testing.T) {
	for _, k := range []string{"wiedza_program", "mowa_program", " harness.program_claude "} {
		if !kluczProgramuTylkoOperatora(k) {
			t.Errorf("klucz %q powinien być zastrzeżony Operatorowi", k)
		}
	}
	if kluczProgramuTylkoOperatora("mowa_jezyk") {
		t.Error("zwykłe ustawienie nie jest zastrzeżone")
	}
}

func TestZachowajParametryOperatora(t *testing.T) {
	wynik := zachowajParametryOperatora(json.RawMessage(`{"base_url":"https://a.example"}`),
		`{"sila":5,"doradca":true,"base_url":"https://b.example"}`)
	var m map[string]any
	if err := json.Unmarshal(wynik, &m); err != nil {
		t.Fatal(err)
	}
	if m["sila"] != float64(5) || m["doradca"] != true || m["base_url"] != "https://a.example" {
		t.Fatalf("niewłaściwe scalenie: %v", m)
	}
}
