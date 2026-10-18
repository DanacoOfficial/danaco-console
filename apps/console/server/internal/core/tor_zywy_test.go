// Cały zestaw sprawdzianów rdzenia można puścić przez tor programów: z zmienną DANACO_PROGRAMS_MCP programy z polem
// Nexus idą na serwer programów, a te same sprawdziany mierzą skutek. Bez zmiennej nic się nie zmienia.
package core

import (
	"fmt"
	"os"
	"testing"

	"danacoconsole/server/internal/zewnetrzne"
)

func TestMain(m *testing.M) {
	// Sprawdziany pobierania stawiają serwery próbne na loopback; blokadę
	// adresów lokalnych sprawdzają osobne testy (t.Setenv z pustą wartością).
	_ = os.Setenv(zmiennaAdresyLokalnePobran, "1")
	wlaczono, err := zewnetrzne.WlaczZeSrodowiska()
	if err != nil {
		fmt.Fprintln(os.Stderr, "tor programów:", err)
		os.Exit(1)
	}
	kod := m.Run()
	if wlaczono {
		zewnetrzne.WylaczTor()
	}
	os.Exit(kod)
}

// pomijPrzyTorzeProgramow pomija sprawdzian, który symuluje brak programu zmiennymi lokalnego środowiska; program na
// serwerze programów nie podlega takiej symulacji, a brak serwera sprawdza osobny sprawdzian toru.
func pomijPrzyTorzeProgramow(t *testing.T) {
	t.Helper()
	if zewnetrzne.TorAktywny() {
		t.Skip("sprawdzian symuluje brak programu na maszynie rdzenia, a programy idą na serwer programów")
	}
}
