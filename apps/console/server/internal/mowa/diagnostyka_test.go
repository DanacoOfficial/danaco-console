package mowa

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// Diagnostyka dołączana do odmowy ma granicę i zachowuje koniec tekstu, w
// którym stoi przyczyna; cięcie nie rozłupuje polskiej litery.
func TestOgonDiagnostykiUcinaPoczatekIZachowujeKoniec(t *testing.T) {
	dluga := strings.Repeat("pobieranie 10%\r", 20000) + "x" + strings.Repeat("ą", 3000) + "\nValueError: brak modelu"
	ogon := ogonDiagnostyki(dluga)
	if !utf8.ValidString(ogon) {
		t.Fatal("ogon diagnostyki nie jest poprawnym UTF-8")
	}
	if len(ogon) > granicaDiagnostykiWOdmowie+100 {
		t.Fatalf("ogon ma %d bajtów, granica %d", len(ogon), granicaDiagnostykiWOdmowie)
	}
	if !strings.HasSuffix(ogon, "ValueError: brak modelu") {
		t.Fatalf("zgubiono koniec diagnostyki: %q", ogon[len(ogon)-40:])
	}
	if krotka := ogonDiagnostyki("  krótka  "); krotka != " — pomocnik powiedział: krótka" {
		t.Fatalf("krótka diagnostyka zmieniona: %q", krotka)
	}
}
