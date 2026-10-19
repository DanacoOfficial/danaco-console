package core

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestOdczytajPlikZwyklyOdmawiaWszystkiegoPozaPlikiemWGranicy mierzy odczyt pliku wskazanego ścieżką
// z żądania: plik w granicy wraca w całości, a katalog, urządzenie i plik ponad granicę odmawiają,
// zamiast czytać bez końca albo ponad granicę.
func TestOdczytajPlikZwyklyOdmawiaWszystkiegoPozaPlikiemWGranicy(t *testing.T) {
	katalog := t.TempDir()
	maly := filepath.Join(katalog, "maly.txt")
	if err := os.WriteFile(maly, []byte("treść"), 0o644); err != nil {
		t.Fatal(err)
	}
	bajty, err := odczytajPlikZwykly(maly, 16)
	if err != nil || string(bajty) != "treść" {
		t.Fatalf("plik w granicy: %q, %v", bajty, err)
	}

	if _, err := odczytajPlikZwykly(maly, 3); !errors.Is(err, errPlikPrzekraczaGranice) {
		t.Errorf("plik ponad granicę: błąd %v, miał być errPlikPrzekraczaGranice", err)
	}
	if _, err := odczytajPlikZwykly(katalog, 1<<20); err == nil {
		t.Error("katalog został odczytany jak plik")
	}
	if _, err := os.Stat("/dev/zero"); err == nil {
		gotowe := make(chan error, 1)
		go func() {
			_, err := odczytajPlikZwykly("/dev/zero", 1<<20)
			gotowe <- err
		}()
		select {
		case err := <-gotowe:
			if err == nil {
				t.Error("/dev/zero został odczytany jak plik")
			}
		case <-time.After(5 * time.Second):
			t.Fatal("odczyt /dev/zero nie skończył się — urządzenie czytane bez końca")
		}
	}
}

// TestMagazynBibliotekiNieWciagaUrzadzenia mierzy wciąganie pliku do magazynu treści: urządzenie
// wskazane jako źródło odmawia od razu, zamiast wypełniać dysk bez końca.
func TestMagazynBibliotekiNieWciagaUrzadzenia(t *testing.T) {
	if _, err := os.Stat("/dev/zero"); err != nil {
		t.Skip("brak /dev/zero na tym systemie")
	}
	magazyn := &magazynTresciBiblioteki{katalog: t.TempDir()}
	gotowe := make(chan error, 1)
	go func() {
		_, _, _, err := magazyn.ZapiszZePliku("/dev/zero")
		gotowe <- err
	}()
	select {
	case err := <-gotowe:
		if !errors.Is(err, ErrZrodloTresciNieczytelne) {
			t.Errorf("wciągnięcie /dev/zero: błąd %v, miał być ErrZrodloTresciNieczytelne", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("wciąganie /dev/zero nie skończyło się — magazyn kopiuje urządzenie bez końca")
	}
}
