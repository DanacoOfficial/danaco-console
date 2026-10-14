// Silnik mowy przy włączonym torze programów: pomocnik idzie na serwer programów, a jego niedostępność jest
// odmową nazywającą serwer, nie brakiem biblioteki w Pythonie.
package mowa

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"danacoconsole/server/internal/session"
	"danacoconsole/server/internal/zewnetrzne"
)

func TestPomocnikMowyNaNiedostepnymSerwerzeProgramowDajeOdmoweZSerwerem(t *testing.T) {
	if err := zewnetrzne.WlaczTor(zewnetrzne.UstawieniaToru{SerwerMCP: "/nie/ma/serwera.py", Interpreter: "/nie/ma/interpretera"}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(zewnetrzne.WylaczTor)

	pomocnik := Pomocnik{Program: "python3", Skrypt: "/tmp/transkrypcja.py", Nexus: programMowyNaNexusie}
	wynik, err := Uruchom(context.Background(), nil, session.Okno{}, session.Zasady{}, session.Obszar{},
		pomocnik, pomocnik.Argumenty("--wersja"), "", time.Minute)
	if err == nil {
		t.Fatalf("uruchomienie bez serwera programów udało się: %q", wynik.Wyjscie)
	}
	odmowa := odmowaUruchomienia("", err, wynik)
	var brak *BrakSilnika
	if !errors.As(odmowa, &brak) || !brak.NaSerwerzeProgramow {
		t.Fatalf("oczekiwano odmowy BrakSilnika z serwera programów, jest: %T %v", odmowa, odmowa)
	}
	if !strings.Contains(odmowa.Error(), "serwerem programów") || strings.Contains(odmowa.Error(), "biblioteki faster-whisper") {
		t.Fatalf("odmowa myli niedostępny serwer z brakiem biblioteki: %v", odmowa)
	}
}

func TestPomocnikBezToruStartujeLokalnie(t *testing.T) {
	pomocnik := Pomocnik{Program: "python3", Skrypt: "/tmp/transkrypcja.py"}
	_, err := Uruchom(context.Background(), nil, session.Okno{}, session.Zasady{}, session.Obszar{},
		pomocnik, pomocnik.Argumenty("--wersja"), "", time.Minute)
	if err == nil || !strings.Contains(err.Error(), "nie ma uruchamiacza procesów") {
		t.Fatalf("pomocnik bez toru powinien iść dotychczasową drogą, jest: %v", err)
	}
}

func TestPytanieOGotowoscNiesieModelIKatalogModeli(t *testing.T) {
	argumenty := argumentyGotowosci("small", "/danaco-nexus/danaco-programs/modele/mowa")
	oczekiwane := []string{"--wersja", "--model", "small", "--katalog-modeli", "/danaco-nexus/danaco-programs/modele/mowa"}
	if strings.Join(argumenty, " ") != strings.Join(oczekiwane, " ") {
		t.Fatalf("argumenty gotowości: %v", argumenty)
	}
	if bez := argumentyGotowosci("small", " "); len(bez) != 3 {
		t.Fatalf("bez katalogu modeli pomocnik szuka w pamięci podręcznej biblioteki: %v", bez)
	}
}
