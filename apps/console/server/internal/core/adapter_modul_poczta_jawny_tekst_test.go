package core

import (
	"context"
	"testing"

	"danacoconsole/server/internal/dane"
	"danacoconsole/server/internal/konfiguracja"
	"danacoconsole/server/internal/poczta"
)

// Globalna zgoda DANACO_POCZTA_JAWNY_TEKST trafia do nastaw każdego połączenia IMAP i SMTP;
// bez niej nastawy zostają szczelne (fail-closed).
func TestNastawyPocztyNiosaGlobalnaZgodeNaJawnyTekst(t *testing.T) {
	wiersz := dane.SkrzynkaOperatora{Kod: "skrzynka-a", HostOdbioru: "imap.example.com", HostWysylki: "smtp.example.com"}
	ctx := context.Background()

	if nowyAdapterPoczty(nil).nastawy(ctx, wiersz).DopuscJawnyTekst {
		t.Error("domyślnie jawny tekst ma być niedozwolony")
	}
	if !nowyAdapterPoczty(nil).ZJawnymTekstem(true).nastawy(ctx, wiersz).DopuscJawnyTekst {
		t.Error("globalna zgoda nie dotarła do nastaw połączenia")
	}
}

// Nazwa zmiennej w komunikatach błędów poczty jest tą samą, którą czyta konfiguracja.
func TestZmiennaJawnegoTekstuJestWWykazieSrodowiska(t *testing.T) {
	for _, nazwa := range konfiguracja.ZmienneSrodowiska() {
		if nazwa == poczta.ZmiennaJawnegoTekstu {
			return
		}
	}
	t.Errorf("zmienna %s z komunikatów poczty nie występuje w ZmienneSrodowiska", poczta.ZmiennaJawnegoTekstu)
}
