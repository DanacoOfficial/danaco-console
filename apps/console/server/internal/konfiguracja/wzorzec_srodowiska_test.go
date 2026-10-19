package konfiguracja

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// Wzorzec .env.example i wykaz ZmienneSrodowiska mają niczym się nie różnić:
// dokumentacja obiecuje zgodność „co do joty", a rozjazd cicho wprowadza
// operatora w błąd (zmienna czytana przez rdzeń, a niewidoczna we wzorcu, albo
// odwrotnie).
func TestWzorzecSrodowiskaZgodnyZWykazem(t *testing.T) {
	tresc, err := os.ReadFile(filepath.Join("..", "..", "..", ".env.example"))
	if err != nil {
		t.Skipf("brak wzorca .env.example: %v", err)
	}
	wzorzec := map[string]bool{}
	for _, m := range regexp.MustCompile(`(?m)^(DANACO_[A-Z0-9_]+)=`).FindAllStringSubmatch(string(tresc), -1) {
		wzorzec[m[1]] = true
	}
	wykaz := map[string]bool{}
	for _, nazwa := range ZmienneSrodowiska() {
		wykaz[nazwa] = true
		if !wzorzec[nazwa] {
			t.Errorf("zmienna %s jest czytana przez rdzeń, a nie ma jej we wzorcu .env.example", nazwa)
		}
	}
	for nazwa := range wzorzec {
		if !wykaz[nazwa] {
			t.Errorf("wzorzec .env.example deklaruje %s, której nie ma w ZmienneSrodowiska (atrapa)", nazwa)
		}
	}
}
