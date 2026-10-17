// Próba na żywo silnika mowy przez tor programów, na ustawieniach domyślnych: gotowość i transkrypcja nagrania.
// Nagranie wskazuje zmienna DANACO_SPEECH_RECORDING; bez niej i bez DANACO_PROGRAMS_MCP próba się pomija.
package mowa

import (
	"context"
	"os"
	"strings"
	"testing"

	"danacoconsole/server/internal/session"
	"danacoconsole/server/internal/zewnetrzne"
)

func TestUslugaMowyNaSerwerzeProgramow(t *testing.T) {
	nagranie := os.Getenv("DANACO_SPEECH_RECORDING")
	if os.Getenv(zewnetrzne.ZmiennaSerwerProgramow) == "" || nagranie == "" {
		t.Skip("próba na żywo wymaga serwera programów i nagrania")
	}
	if _, err := zewnetrzne.WlaczZeSrodowiska(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(zewnetrzne.WylaczTor)
	t.Chdir("../../..")
	usluga := NowaUsluga(nil)

	gotowosc, err := usluga.Dostepnosc(context.Background(), session.Okno{}, session.Zasady{}, session.Obszar{})
	if err != nil || !gotowosc.Gotowy {
		t.Fatalf("gotowość silnika: %+v %v", gotowosc, err)
	}
	t.Logf("gotowość: %+v", gotowosc)

	transkrypcja, err := usluga.Transkrybuj(context.Background(), Zlecenie{Odnosnik: nagranie})
	if err != nil {
		t.Fatalf("transkrypcja: %v", err)
	}
	t.Logf("transkrypcja: %+v", transkrypcja)
	if !transkrypcja.Rozpoznano() || !strings.Contains(transkrypcja.Tekst, "Dzień dobry") {
		t.Fatalf("transkrypcja nie niesie oczekiwanej wypowiedzi: %+v", transkrypcja)
	}
}
