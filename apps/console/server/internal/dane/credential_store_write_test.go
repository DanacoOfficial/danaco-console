package dane

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func TestZapiszAtomowo_PozostalosciPoPrzerwanymZapisieNieBlokuja(t *testing.T) {
	katalog := t.TempDir()
	cel := filepath.Join(katalog, "sejf.klucz")
	// Pozostałość po przerwanym zapisie: plik tymczasowy o prawach 0400.
	stary := cel + "." + strconv.Itoa(os.Getpid()) + ".tmp"
	if err := os.WriteFile(stary, []byte("smieci"), 0o400); err != nil {
		t.Fatal(err)
	}
	if err := zapiszAtomowo(cel, []byte("klucz-1"), prawaKlucza, true); err != nil {
		t.Fatalf("zapis klucza mimo pozostałości: %v", err)
	}
	if _, err := os.Stat(stary); !os.IsNotExist(err) {
		t.Errorf("plik tymczasowy powinien zniknąć, err=%v", err)
	}
	// Bez nadpisania: istniejący klucz zostaje nietknięty i nie jest błędem.
	if err := zapiszAtomowo(cel, []byte("klucz-2"), prawaKlucza, true); err != nil {
		t.Fatalf("drugi zapis bez nadpisania: %v", err)
	}
	if tresc, _ := os.ReadFile(cel); string(tresc) != "klucz-1" {
		t.Errorf("klucz nadpisany: %q", tresc)
	}
	// Z nadpisaniem (magazyn poświadczeń): wartość się zmienia.
	if err := zapiszAtomowo(cel, []byte("klucz-3"), 0o600, false); err != nil {
		t.Fatalf("zapis z nadpisaniem: %v", err)
	}
	if tresc, _ := os.ReadFile(cel); string(tresc) != "klucz-3" {
		t.Errorf("brak nadpisania: %q", tresc)
	}
}
