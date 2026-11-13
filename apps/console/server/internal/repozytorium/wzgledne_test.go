package repozytorium

import (
	"os"
	"path/filepath"
	"testing"
)

// Korzeń okna będący dowiązaniem nie psuje ścieżek względnych w odpowiedzi (C-N05).
func TestZmienNazweIPrzeniesGdyKorzenToDowiazanie(t *testing.T) {
	prawdziwy := t.TempDir()
	dowiazanie := filepath.Join(t.TempDir(), "okno")
	if err := os.Symlink(prawdziwy, dowiazanie); err != nil {
		t.Skipf("dowiązania symboliczne niedostępne: %v", err)
	}
	if err := os.Mkdir(filepath.Join(prawdziwy, "cel"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(prawdziwy, "a.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	nowa, err := ZmienNazwe(dowiazanie, "a.txt", "b.txt")
	if err != nil || nowa != "b.txt" {
		t.Fatalf("ZmienNazwe: (%q, %v), oczekiwano (b.txt, nil)", nowa, err)
	}
	przeniesione, err := Przenies(dowiazanie, []string{"b.txt"}, "cel")
	if err != nil || len(przeniesione) != 1 || przeniesione[0] != "cel/b.txt" {
		t.Fatalf("Przenies: (%v, %v), oczekiwano ([cel/b.txt], nil)", przeniesione, err)
	}
}
