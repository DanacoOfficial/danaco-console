package zewnetrzne

import (
	"bufio"
	"strings"
	"testing"
)

func TestCzytajWierszOgraniczaRozmiar(t *testing.T) {
	dlugi := strings.Repeat("a", 5000) + "\n"
	linia, err := czytajWiersz(bufio.NewReaderSize(strings.NewReader(dlugi), 16), 1<<20)
	if err != nil || string(linia) != dlugi {
		t.Fatalf("wiersz w granicy: len=%d err=%v", len(linia), err)
	}
	if _, err := czytajWiersz(bufio.NewReaderSize(strings.NewReader(dlugi), 16), 1000); err != errWierszaMcpZaDlugi {
		t.Errorf("wiersz ponad granicę: oczekiwano errWierszaMcpZaDlugi, jest %v", err)
	}
}
