package tokenizator

import (
	"strings"
	"testing"
)

// Granice liczenia: tekst ze znacznikami specjalnymi słownika, niepoprawny UTF-8
// i tekst bardzo długi nie mogą dać zera ani paniki — zero znaczyłoby, że okno
// kontekstu jest puste.
func TestPoliczNaGranicach(t *testing.T) {
	licznik, err := DlaModelu("gpt-4o")
	if err != nil {
		t.Skipf("brak słownika: %v", err)
	}
	przypadki := map[string]string{
		"znacznik specjalny":     "<|endoftext|> koniec",
		"niepoprawny utf8":       "zażółć \xff\xfe gęślą jaźń",
		"same spacje":            strings.Repeat(" ", 1000),
		"emoji i łączniki":       "👨‍👩‍👧‍👦 życie",
		"powtórzenie bez spacji": strings.Repeat("a", 50000),
	}
	for nazwa, tekst := range przypadki {
		if liczba := licznik.Policz(tekst); liczba <= 0 {
			t.Errorf("%s: policzono %d żetonów dla niepustego tekstu", nazwa, liczba)
		}
	}
	if liczba := licznik.Policz(""); liczba != 0 {
		t.Errorf("pusty tekst: %d", liczba)
	}
}
