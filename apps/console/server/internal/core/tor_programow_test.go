// Zachowanie rdzenia przy włączonym torze programów, gdy serwer programów nie odpowiada.
package core

import (
	"context"
	"os"
	"strings"
	"testing"

	"danacoconsole/server/internal/zewnetrzne"
)

func wlaczTorNiedostepny(t *testing.T) {
	t.Helper()
	if os.Getenv(zewnetrzne.ZmiennaSerwerProgramow) != "" {
		t.Skip("zestaw idzie przez prawdziwy serwer programów; sprawdzian zakłada niedostępny")
	}
	err := zewnetrzne.WlaczTor(zewnetrzne.UstawieniaToru{
		SerwerMCP: "/nie/ma/serwera.py", Interpreter: "/nie/ma/interpretera",
	})
	if err != nil {
		t.Fatalf("nie można włączyć toru: %v", err)
	}
	t.Cleanup(zewnetrzne.WylaczTor)
}

func TestKorektaOdmawiaGdySerwerProgramowNieOdpowiada(t *testing.T) {
	wlaczTorNiedostepny(t)
	adapter := &adapterTlumaczenia{uruchamiacz: uruchamiaczNieruszany{}}

	ustalenia, err := adapter.ustaleniaSilnikow(context.Background(), "pl-PL", "Zdanie do sprawdzenia.")
	if err == nil {
		t.Fatalf("korekta bez serwera programów zwróciła %d ustaleń zamiast odmowy", len(ustalenia))
	}
	if !strings.Contains(err.Error(), "serwerem programów") || !strings.Contains(err.Error(), "naprawa:") {
		t.Fatalf("odmowa nie nazywa serwera programów i naprawy: %v", err)
	}
}

func TestProgramyPrzepieteNaTorNieStojaBezSerweraProgramow(t *testing.T) {
	wlaczTorNiedostepny(t)

	for _, narzedzie := range []zewnetrzne.Narzedzie{
		narzedzieTiki, narzedzieLanguageToola, narzedzieTesseract, narzedzieFfmpeg, narzedzieImageMagick("magick"),
	} {
		if zewnetrzne.Stoi(narzedzie) {
			t.Errorf("%s stoi mimo niedostępnego serwera programów", narzedzie.Nazwa)
		}
	}
}

func TestNarzedziaLokalneNieIdaNaSerwerProgramow(t *testing.T) {
	for nazwa, narzedzie := range map[string]zewnetrzne.Narzedzie{
		"Chromium": narzedzieChromium(), "autocannon": narzedzieAutocannon, "kubectl": narzedzieKubectl,
		"gofmt": narzedzieGofmt, "skaner": narzedzieSkanera, "druk Windows": narzedzieDrukuWindows,
		"PSScriptAnalyzer": narzedziePowerShell,
	} {
		if narzedzie.Nexus != "" {
			t.Errorf("%s ma pole Nexus %q, a ma zostać na maszynie rdzenia", nazwa, narzedzie.Nexus)
		}
	}
}
