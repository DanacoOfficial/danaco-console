package models

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestKlientKanaluNiePodazaZaPrzekierowaniemNaInnyHost(t *testing.T) {
	var obcyOtrzymal atomic.Bool
	obcy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		obcyOtrzymal.Store(true)
	}))
	defer obcy.Close()
	wlasciwy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, obcy.URL, http.StatusTemporaryRedirect)
	}))
	defer wlasciwy.Close()

	klient := klientKanalu(Definicja{Kod: "k"})
	zadanie, _ := http.NewRequest(http.MethodPost, wlasciwy.URL, strings.NewReader("{}"))
	zadanie.Header.Set("x-api-key", "tajny-klucz-123456")
	odpowiedz, err := klient.Do(zadanie)
	if err != nil {
		t.Fatalf("zadanie: %v", err)
	}
	defer odpowiedz.Body.Close()
	if obcyOtrzymal.Load() {
		t.Fatal("klucz w nagłówku niestandardowym dotarł do obcego hosta po przekierowaniu")
	}
	if odpowiedz.StatusCode != http.StatusTemporaryRedirect {
		t.Errorf("oczekiwano zwrotu odpowiedzi 307, jest %d", odpowiedz.StatusCode)
	}
}

func TestBladOdpowiedziUkrywaKlucz(t *testing.T) {
	serwer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte("zły klucz: " + r.Header.Get("x-api-key")))
	}))
	defer serwer.Close()

	d := Definicja{Kod: "k", Parametry: map[string]any{"naglowek_klucza": "x-api-key"}}
	zadanie, _ := http.NewRequest(http.MethodGet, serwer.URL, nil)
	zadanie.Header.Set("x-api-key", "sk-bardzo-tajny-klucz-123456")
	odpowiedz, err := klientKanalu(d).Do(zadanie)
	if err != nil {
		t.Fatal(err)
	}
	defer odpowiedz.Body.Close()
	blad := bladOdpowiedzi(d, odpowiedz)
	if strings.Contains(blad.Error(), "sk-bardzo-tajny-klucz-123456") {
		t.Fatalf("klucz wyciekł w błędzie dostawcy: %v", blad)
	}
}
