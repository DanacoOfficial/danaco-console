package zewnetrzne

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// Cięcie komunikatów w bajtach nie może rozłupać polskiej litery: odmowa
// z niepoprawnym UTF-8 na końcu wraca do Operatora jako znak zastępczy.
func TestPrzyciecieKomunikatowZachowujeUtf8(t *testing.T) {
	// „ą" zajmuje dwa bajty; jeden znak ASCII z przodu przesuwa litery tak, że granica 400 trafia w środek litery.
	dlugi := "x" + strings.Repeat("ą", 500)
	przypadki := map[string]string{
		"skroc":            skroc(dlugi),
		"skrocTekst":       skrocTekst(dlugi, 401),
		"opisDiagnostyki":  opisDiagnostyki(dlugi),
		"przytnijDoBajtow": przytnijDoBajtow(dlugi, 399),
	}
	for nazwa, wynik := range przypadki {
		if !utf8.ValidString(wynik) {
			t.Errorf("%s: wynik nie jest poprawnym UTF-8: %q", nazwa, wynik)
		}
		if !strings.HasSuffix(wynik, "…") {
			t.Errorf("%s: brak wielokropka po ucięciu: %q", nazwa, wynik)
		}
	}
	if krotki := przytnijDoBajtow("krótki", 400); krotki != "krótki" {
		t.Errorf("krótki tekst zmieniony: %q", krotki)
	}
}
