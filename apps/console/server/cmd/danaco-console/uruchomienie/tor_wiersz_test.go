package uruchomienie

import (
	"bufio"
	"errors"
	"strings"
	"testing"
)

func TestCzytajWierszOgraniczonyTora(t *testing.T) {
	czytnik := bufio.NewReaderSize(strings.NewReader("abc\n"+strings.Repeat("z", 100)+"\n"), 16)
	wiersz, err := czytajWierszOgraniczony(czytnik, 50)
	if err != nil || string(wiersz) != "abc\n" {
		t.Fatalf("krótki wiersz = %q, %v", wiersz, err)
	}
	if _, err := czytajWierszOgraniczony(czytnik, 50); !errors.Is(err, errWierszZaDlugi) {
		t.Errorf("zbyt długi wiersz: błąd %v, oczekiwano errWierszZaDlugi", err)
	}
}
