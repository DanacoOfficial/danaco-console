package transport

import (
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

// Rodzaj zawartości pakietu klienta rozstrzyga się w rdzeniu, nie w bazie typów
// maszyny: przeglądarka odrzuca manifest oddany jako zwykły tekst, a odrzucony
// manifest odbiera telefonowi szerokość urządzenia.

// pakietProbny zakłada katalog pakietu z plikami, których typ ma być nazwany.
func pakietProbny(t *testing.T) string {
	t.Helper()
	katalog := t.TempDir()
	pliki := map[string]string{
		"index.html":           "<!doctype html><title>x</title>",
		"manifest.json":        `{"name":"x"}`,
		"manifest.webmanifest": `{"name":"x"}`,
		"dane.json":            `{"name":"x"}`,
		"arkusz.css":           "body{}",
	}
	for nazwa, tresc := range pliki {
		if err := os.WriteFile(filepath.Join(katalog, nazwa), []byte(tresc), 0o600); err != nil {
			t.Fatalf("zakładanie pakietu próbnego: %v", err)
		}
	}
	return katalog
}

func odpowiedzStatyki(t *testing.T, katalog, sciezka string) *http.Response {
	t.Helper()
	uchwyt := uchwytStatyki(katalog, log.New(os.Stderr, "", 0))
	zapis := httptest.NewRecorder()
	uchwyt.ServeHTTP(zapis, httptest.NewRequest(http.MethodGet, sciezka, nil))
	return zapis.Result()
}

func TestStatykaNazywaTypManifestu(t *testing.T) {
	katalog := pakietProbny(t)
	oczekiwane := map[string]string{
		"/manifest.json":        "application/manifest+json",
		"/manifest.webmanifest": "application/manifest+json",
		"/dane.json":            "application/json; charset=utf-8",
		"/arkusz.css":           "text/css; charset=utf-8",
		"/":                     "text/html; charset=utf-8",
	}
	for sciezka, typ := range oczekiwane {
		odp := odpowiedzStatyki(t, katalog, sciezka)
		if odp.StatusCode != http.StatusOK {
			t.Fatalf("%s: kod %d, oczekiwano 200", sciezka, odp.StatusCode)
		}
		if got := odp.Header.Get("Content-Type"); got != typ {
			t.Errorf("%s: typ %q, oczekiwano %q", sciezka, got, typ)
		}
	}
}

// Trasa awaryjna jednej strony musi zostać nienaruszona: adres widoku bez pliku
// w pakiecie dostaje dokument wejściowy, nie odmowę.
func TestStatykaOddajeIndeksNaNieznanejSciezce(t *testing.T) {
	katalog := pakietProbny(t)
	odp := odpowiedzStatyki(t, katalog, "/centrum")
	if odp.StatusCode != http.StatusOK {
		t.Fatalf("kod %d, oczekiwano 200", odp.StatusCode)
	}
	if got := odp.Header.Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Errorf("typ %q, oczekiwano dokumentu wejściowego", got)
	}
}

// Adres o poziom głębiej rozwiązałby adresy paczek względem tego poziomu, więc
// wraca do korzenia zamiast otwierać okno bez arkusza i bez modułu.
func TestStatykaWracaDoKorzeniaZeSciezkiGlebszej(t *testing.T) {
	katalog := pakietProbny(t)
	odp := odpowiedzStatyki(t, katalog, "/przeplyw/centrum-dowodzenia.html")
	if odp.StatusCode != http.StatusFound {
		t.Fatalf("kod %d, oczekiwano 302", odp.StatusCode)
	}
	if cel := odp.Header.Get("Location"); cel != "/" {
		t.Errorf("cel %q, oczekiwano \"/\"", cel)
	}
}
