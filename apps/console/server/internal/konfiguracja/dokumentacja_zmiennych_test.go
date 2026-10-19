package konfiguracja

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Zmienne, które dokumentacja kiedyś opisywała, a kod żadnej z nich nie czyta. Opis zmiennej
// bez odczytu to tylko mock: Operator ustawia ją i nic się nie dzieje. Test nie pozwala im wrócić
// do dokumentacji, dopóki jakiś kod (Go, Rust, skrypt, TypeScript) ich nie odczyta.
var zmienneNieczytaneZKodu = []string{"DANACO_NO_SHELL", "DANACO_INTERFACE_ADDRESS"}

func TestDokumentacjaNieOpisujeZmiennychBezOdczytuWKodzie(t *testing.T) {
	korzenKonsoli := filepath.Join("..", "..", "..")
	docs := filepath.Join(korzenKonsoli, "..", "..", "docs")
	if _, err := os.Stat(docs); err != nil {
		t.Skipf("brak katalogu docs: %v", err)
	}

	rozszerzeniaKodu := map[string]bool{".go": true, ".rs": true, ".sh": true, ".ts": true, ".mjs": true, ".js": true, ".py": true}
	wKodzie := map[string]bool{}
	_ = filepath.WalkDir(korzenKonsoli, func(sciezka string, wpis fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if wpis.IsDir() {
			if nazwa := wpis.Name(); nazwa == "node_modules" || nazwa == "target" || nazwa == "dist" {
				return fs.SkipDir
			}
			return nil
		}
		// Ten plik sam wymienia nazwy, więc nie liczy się jako odczyt.
		if !rozszerzeniaKodu[filepath.Ext(sciezka)] || strings.HasSuffix(sciezka, "dokumentacja_zmiennych_test.go") {
			return nil
		}
		tresc, err := os.ReadFile(sciezka)
		if err != nil {
			return nil
		}
		for _, nazwa := range zmienneNieczytaneZKodu {
			if strings.Contains(string(tresc), nazwa) {
				wKodzie[nazwa] = true
			}
		}
		return nil
	})

	_ = filepath.WalkDir(docs, func(sciezka string, wpis fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if wpis.IsDir() {
			if wpis.Name() == "management" {
				return fs.SkipDir
			}
			return nil
		}
		if filepath.Ext(sciezka) != ".md" || wpis.Name() == "LICENSE.md" {
			return nil
		}
		tresc, err := os.ReadFile(sciezka)
		if err != nil {
			return nil
		}
		for _, nazwa := range zmienneNieczytaneZKodu {
			if strings.Contains(string(tresc), nazwa) && !wKodzie[nazwa] {
				t.Errorf("%s opisuje zmienną %s, której żaden kod nie czyta", sciezka, nazwa)
			}
		}
		return nil
	})
}
