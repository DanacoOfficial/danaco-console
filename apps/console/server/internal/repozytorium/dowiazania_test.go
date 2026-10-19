package repozytorium

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// korzenZDowiazaniem zakłada korzeń roboczy z dowiązaniem do katalogu poza nim.
func korzenZDowiazaniem(t *testing.T) (korzen, poza string) {
	t.Helper()
	korzen = t.TempDir()
	poza = t.TempDir()
	if err := os.Symlink(poza, filepath.Join(korzen, "ln")); err != nil {
		t.Skipf("dowiązania symboliczne niedostępne: %v", err)
	}
	return korzen, poza
}

func TestZalozOdmawiaPrzezDowiazanieDoNieistniejacychKatalogow(t *testing.T) {
	korzen, poza := korzenZDowiazaniem(t)

	for _, sciezka := range []string{"ln/nowy/plik.txt", "ln/plik.txt"} {
		if err := Zaloz(korzen, sciezka, false); !errors.Is(err, ErrPozaObszarem) {
			t.Errorf("Zaloz(%q): błąd %v, oczekiwano ErrPozaObszarem", sciezka, err)
		}
	}
	if err := Zaloz(korzen, "ln/katalog/glebiej", true); !errors.Is(err, ErrPozaObszarem) {
		t.Errorf("Zaloz katalogu przez dowiązanie: błąd %v, oczekiwano ErrPozaObszarem", err)
	}
	wpisy, _ := os.ReadDir(poza)
	if len(wpisy) != 0 {
		t.Fatalf("poza korzeniem powstały wpisy: %v", wpisy)
	}
}

func TestZalozOdmawiaPrzezDowiazanieWiszace(t *testing.T) {
	korzen := t.TempDir()
	if err := os.Symlink(filepath.Join(t.TempDir(), "brak"), filepath.Join(korzen, "wisi")); err != nil {
		t.Skipf("dowiązania symboliczne niedostępne: %v", err)
	}
	if err := Zaloz(korzen, "wisi/a/b.txt", false); !errors.Is(err, ErrPozaObszarem) {
		t.Fatalf("błąd %v, oczekiwano ErrPozaObszarem", err)
	}
}

func TestZalozDzialaWewnatrzKorzeniaZNieistniejacymiKatalogami(t *testing.T) {
	korzen := t.TempDir()
	if err := Zaloz(korzen, "a/b/c.txt", false); err != nil {
		t.Fatalf("założenie w korzeniu: %v", err)
	}
	if _, err := os.Stat(filepath.Join(korzen, "a", "b", "c.txt")); err != nil {
		t.Fatalf("plik nie powstał: %v", err)
	}
}

func TestSzukanieIZamianaPomijajaDowiazaniaDoPlikow(t *testing.T) {
	korzen := t.TempDir()
	poza := t.TempDir()
	cel := filepath.Join(poza, "sekret.txt")
	if err := os.WriteFile(cel, []byte("haslo=stare\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(cel, filepath.Join(korzen, "wskaznik.txt")); err != nil {
		t.Skipf("dowiązania symboliczne niedostępne: %v", err)
	}
	zapiszPlik(t, korzen, "swoj.txt", "haslo=stare\n")

	_, zmienione, _, err := Zamien(korzen, ZadanieZamiany{Wzorzec: "stare", Zamiana: "nowe"})
	if err != nil {
		t.Fatalf("Zamien: %v", err)
	}
	if len(zmienione) != 1 || zmienione[0] != "swoj.txt" {
		t.Fatalf("zmienione = %v, oczekiwano tylko swoj.txt", zmienione)
	}
	bajty, _ := os.ReadFile(cel)
	if string(bajty) != "haslo=stare\n" {
		t.Fatalf("plik poza korzeniem został zmieniony: %q", bajty)
	}

	pliki, err := PlikiDoPrzejrzenia(korzen, nil)
	if err != nil {
		t.Fatalf("PlikiDoPrzejrzenia: %v", err)
	}
	for _, p := range pliki {
		if filepath.Base(p) == "wskaznik.txt" {
			t.Fatalf("dowiązanie do pliku trafiło do przeglądu: %v", pliki)
		}
	}
}
