package stdio

import (
	"bufio"
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"danacoconsole/server/internal/narzedzia"
)

type pustyKatalog struct{}

func (pustyKatalog) Narzedzia(context.Context) []narzedzia.Narzedzie { return nil }
func (pustyKatalog) Wywolaj(context.Context, string, map[string]any) (string, error) {
	return "", nil
}

func TestWierszPonadGranicaDajeBladIServerPracujeDalej(t *testing.T) {
	za := strings.Repeat("a", granicaWierszaWejscia+1024)
	wejscie := za + "\n" + `{"jsonrpc":"2.0","id":1,"method":"ping"}` + "\n"
	var wyjscie strings.Builder
	if err := Obsluguj(context.Background(), pustyKatalog{}, strings.NewReader(wejscie), &wyjscie); err != nil {
		t.Fatalf("Obsluguj: %v", err)
	}
	odpowiedzi := strings.Split(strings.TrimSpace(wyjscie.String()), "\n")
	if len(odpowiedzi) < 2 {
		t.Fatalf("oczekiwano odpowiedzi na zbyt długi wiersz i na kolejne wywołanie, jest: %q", wyjscie.String())
	}
	if !strings.Contains(odpowiedzi[0], "error") {
		t.Errorf("zbyt długi wiersz bez błędu: %s", odpowiedzi[0])
	}
}

func TestObslugujZatrzymujeSiePrzyMilczacymWejsciu(t *testing.T) {
	czytnik, pisarz := io.Pipe()
	defer pisarz.Close()
	kontekst, zatrzymaj := context.WithCancel(context.Background())
	gotowe := make(chan error, 1)
	go func() { gotowe <- Obsluguj(kontekst, pustyKatalog{}, czytnik, io.Discard) }()
	zatrzymaj()
	select {
	case err := <-gotowe:
		if err != nil {
			t.Errorf("Obsluguj: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Obsluguj nie wrócił po zamknięciu kontekstu przy milczącym wejściu")
	}
}

func TestCzytajWierszOgraniczonyOdrzucaNadmiar(t *testing.T) {
	czytnik := bufio.NewReaderSize(strings.NewReader(strings.Repeat("b", granicaWierszaWejscia+10)+"\nkrótki\n"), 16)
	if _, err := czytajWierszOgraniczony(czytnik); !errors.Is(err, errWierszZaDlugi) {
		t.Fatalf("błąd %v, oczekiwano errWierszZaDlugi", err)
	}
	wiersz, err := czytajWierszOgraniczony(czytnik)
	if err != nil || string(wiersz) != "krótki\n" {
		t.Errorf("kolejny wiersz = %q, %v", wiersz, err)
	}
}
