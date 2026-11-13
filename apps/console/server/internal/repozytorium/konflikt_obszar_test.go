package repozytorium

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-git/go-git/v5"

	"danacoconsole/shared"
)

func TestKonfliktIRozstrzygnieciaOdmawiajaPozaKorzeniem(t *testing.T) {
	korzen, poza := korzenZDowiazaniem(t)
	if _, err := git.PlainInit(korzen, false); err != nil {
		t.Fatalf("init repozytorium: %v", err)
	}
	tajny := filepath.Join(poza, "tajne.txt")
	if err := os.WriteFile(tajny, []byte("<<<<<<< HEAD\nx\n=======\ny\n>>>>>>> inna\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, sciezka := range []string{"../" + filepath.Base(poza) + "/tajne.txt", "ln/tajne.txt"} {
		if _, err := Konflikt(korzen, sciezka); !errors.Is(err, ErrPozaObszarem) {
			t.Errorf("Konflikt(%q): błąd %v, oczekiwano ErrPozaObszarem", sciezka, err)
		}
		_, err := RozstrzygnijKonflikt(korzen, sciezka, shared.ConflictResolutionKindManual, "nadpisane")
		if !errors.Is(err, ErrPozaObszarem) {
			t.Errorf("RozstrzygnijKonflikt(%q): błąd %v, oczekiwano ErrPozaObszarem", sciezka, err)
		}
	}
	zawartosc, _ := os.ReadFile(tajny)
	if string(zawartosc) == "nadpisane" {
		t.Fatal("plik poza korzeniem został nadpisany")
	}
}

func TestTrescRoboczaNieCzytaPrzezDowiazanie(t *testing.T) {
	korzen, poza := korzenZDowiazaniem(t)
	if err := os.WriteFile(filepath.Join(poza, "a.txt"), []byte("sekret"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := trescRobocza(korzen, "ln/a.txt"); got != "" {
		t.Errorf("trescRobocza przez dowiązanie oddała %q", got)
	}
	if err := os.WriteFile(filepath.Join(korzen, "b.txt"), []byte("ok"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := trescRobocza(korzen, "b.txt"); got != "ok" {
		t.Errorf("trescRobocza zwykłego pliku = %q", got)
	}
}
