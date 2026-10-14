// Próba na żywo silnika mowy przez tor programów, na ustawieniach domyślnych: gotowość i transkrypcja nagrania.
// Nagranie wskazuje zmienna DANACO_MOWA_NAGRANIE; bez niej i bez DANACO_PROGRAMS_MCP próba się pomija.
package mowa

import (
	"context"
	"os"
	"strings"
	"testing"

	"danacoconsole/server/internal/session"
	"danacoconsole/server/internal/zewnetrzne"
)

func TestSilnikMowyNaSerwerzeProgramow(t *testing.T) {
	nagranie := os.Getenv("DANACO_MOWA_NAGRANIE")
	if os.Getenv(zewnetrzne.ZmiennaSerwerProgramow) == "" || nagranie == "" {
		t.Skip("próba na żywo wymaga serwera programów i nagrania")
	}
	if _, err := zewnetrzne.WlaczZeSrodowiska(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(zewnetrzne.WylaczTor)
	t.Chdir("../../..")
	silnik := NowySilnik(nil)

	gotowosc, err := silnik.Dostepnosc(context.Background(), session.Okno{}, session.Zasady{}, session.Obszar{})
	if err != nil || !gotowosc.Gotowy {
		t.Fatalf("gotowość silnika: %+v %v", gotowosc, err)
	}
	t.Logf("gotowość: %+v", gotowosc)

	transkrypcja, err := silnik.Transkrybuj(context.Background(), Zlecenie{Odnosnik: nagranie})
	if err != nil {
		t.Fatalf("transkrypcja: %v", err)
	}
	t.Logf("transkrypcja: %+v", transkrypcja)
	if !transkrypcja.Rozpoznano() || !strings.Contains(transkrypcja.Tekst, "Dzień dobry") {
		t.Fatalf("transkrypcja nie niesie oczekiwanej wypowiedzi: %+v", transkrypcja)
	}
}
