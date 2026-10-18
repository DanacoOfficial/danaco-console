package injection

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestKwotaPulapuNieZaokraglaDoZera(t *testing.T) {
	if got := kwotaPulapu(0.004); got != "0.004" {
		t.Errorf("pułap 0.004 -> %q", got)
	}
	if got := kwotaPulapu(5); got != "5" {
		t.Errorf("pułap 5 -> %q", got)
	}
	if got := kwotaPulapu(0); got != "" {
		t.Errorf("pułap 0 -> %q, oczekiwano pustego", got)
	}
}

func TestKontaZKataloguWidziDowiazaniaDoKatalogow(t *testing.T) {
	baza := t.TempDir()
	cel := t.TempDir()
	if err := os.Mkdir(filepath.Join(baza, "a"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(cel, filepath.Join(baza, "b")); err != nil {
		t.Skip("system nie pozwala na dowiązania:", err)
	}
	if err := os.Mkdir(filepath.Join(baza, "_ukryty"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(baza, "plik"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	konta, err := KontaZKatalogu(baza)
	if err != nil {
		t.Fatal(err)
	}
	if len(konta) != 2 || konta[0].Kod != "a" || konta[1].Kod != "b" {
		t.Fatalf("konta: %+v", konta)
	}
}

func TestCzytajLinieZachowujeSemantykeIKonczyBezNowegoWiersza(t *testing.T) {
	dluga := strings.Repeat("x", 3*rozmiarBuforaLinii)
	czytnik := bufio.NewReaderSize(strings.NewReader(dluga+"\nostatnia"), 4096)
	linia, err := czytajLinie(czytnik)
	if err != nil || linia != dluga {
		t.Fatalf("długa linia: len=%d err=%v", len(linia), err)
	}
	linia, err = czytajLinie(czytnik)
	if linia != "ostatnia" || err == nil {
		t.Fatalf("ostatnia linia bez końca wiersza: %q err=%v", linia, err)
	}
}
