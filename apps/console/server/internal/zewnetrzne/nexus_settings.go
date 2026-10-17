// Odpowiedzialność pliku: konfiguracja toru, którym rdzeń woła programy z katalogu na danaco-nexus
// przez serwer MCP danaco-programy; żadna ścieżka serwera, przydziału ani modeli nie jest zaszyta w kodzie.
package zewnetrzne

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
)

const (
	ZmiennaSerwerProgramow      = "DANACO_PROGRAMS_MCP"
	ZmiennaInterpreterProgramow = "DANACO_PROGRAMY_INTERPRETER"
	ZmiennaPrzydzialProgramow   = "DANACO_PROGRAMS_ASSIGNMENT"
	ZmiennaKatalogProgramow     = "DANACO_PROGRAMY_KATALOG"
	ZmiennaModeleProgramow      = "DANACO_PROGRAMY_MODELE"
)

const (
	interpreterSerweraProgramow = "python3"
	katalogModeliNexusa         = "/danaco-nexus/danaco-programs/modele"
	korzenNexusa                = "/danaco-nexus/"
)

type UstawieniaToru struct {
	SerwerMCP     string
	Interpreter   string
	Przydzial     string
	KatalogKopii  string
	KatalogModeli string
}

var aktywnyTor atomic.Pointer[tor]

func WlaczTor(u UstawieniaToru) error {
	if strings.TrimSpace(u.SerwerMCP) == "" {
		return errors.New("arsenał: tor programów wymaga ścieżki serwera MCP; naprawa: ustawić zmienną " +
			ZmiennaSerwerProgramow)
	}
	if strings.TrimSpace(u.Interpreter) == "" {
		u.Interpreter = interpreterSerweraProgramow
	}
	if strings.TrimSpace(u.KatalogModeli) == "" {
		u.KatalogModeli = katalogModeliNexusa
	}
	if stary := aktywnyTor.Swap(nowyTor(u)); stary != nil {
		stary.zamknij()
	}
	return nil
}

func WylaczTor() {
	if stary := aktywnyTor.Swap(nil); stary != nil {
		stary.zamknij()
	}
}

func TorAktywny() bool {
	return aktywnyTor.Load() != nil
}

// Drugi wynik jest fałszem, gdy zmienna ze ścieżką serwera MCP jest pusta, czyli tor nie jest zamówiony.
func UstawieniaZeSrodowiska() (UstawieniaToru, bool) {
	serwer := strings.TrimSpace(os.Getenv(ZmiennaSerwerProgramow))
	if serwer == "" {
		return UstawieniaToru{}, false
	}
	return UstawieniaToru{
		SerwerMCP:     serwer,
		Interpreter:   strings.TrimSpace(os.Getenv(ZmiennaInterpreterProgramow)),
		Przydzial:     strings.TrimSpace(os.Getenv(ZmiennaPrzydzialProgramow)),
		KatalogKopii:  strings.TrimSpace(os.Getenv(ZmiennaKatalogProgramow)),
		KatalogModeli: strings.TrimSpace(os.Getenv(ZmiennaModeleProgramow)),
	}, true
}

func WlaczZeSrodowiska() (bool, error) {
	u, zamowiony := UstawieniaZeSrodowiska()
	if !zamowiony {
		return false, nil
	}
	return true, WlaczTor(u)
}

// Bez toru ścieżka liczy się od domyślnego katalogu modeli, żeby treść odmów była stała.
func ModelNexusa(czlony ...string) string {
	katalog := katalogModeliNexusa
	if t := aktywnyTor.Load(); t != nil {
		katalog = t.ustawienia.KatalogModeli
	}
	return filepath.Join(append([]string{katalog}, czlony...)...)
}
