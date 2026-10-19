package zdalne

import (
	"context"
	"testing"

	"danacoconsole/server/internal/dane"
)

type nadajnikZapisujacy struct{ wolane []Cel }

func (n *nadajnikZapisujacy) Zawolaj(_ context.Context, cel Cel, _ dane.Powiadomienie) bool {
	n.wolane = append(n.wolane, cel)
	return true
}

// Powiadomienie niesie treść pracy jednego konta, więc doręcza się je wyłącznie
// pod adresy tego konta — urządzenie drugiego konta, czynne i podłączone, nie
// jest jego adresatem.
func TestRozeslijWoliTylkoAdresyKontaPowiadomienia(t *testing.T) {
	cele := []Cel{
		{Rejestracja: 1, KluczKanalu: "gniazdo-pierwszego", KontoID: 1},
		{Rejestracja: 2, KluczKanalu: "gniazdo-drugiego", KontoID: 2},
		{Rejestracja: 3, KluczKanalu: "drugie-gniazdo-pierwszego", KontoID: 1},
	}
	nadajnik := &nadajnikZapisujacy{}
	przyjeli := rozeslij(context.Background(), nadajnik, cele, dane.Powiadomienie{ID: 7, KontoID: 1})
	if len(przyjeli) != 2 || przyjeli[0] != 1 || przyjeli[1] != 3 {
		t.Fatalf("doręczono pod rejestracje %v, oczekiwano [1 3]", przyjeli)
	}
	for _, cel := range nadajnik.wolane {
		if cel.KontoID != 1 {
			t.Errorf("zawołano adres konta %d: %q", cel.KontoID, cel.KluczKanalu)
		}
	}
}
