package store

import (
	"path/filepath"
	"testing"
)

// Ścieżka ze znakiem „?” ucięłaby się w DSN i otworzyła inny plik — odmowa
// pada przed otwarciem (B-N03).
func TestOtworzOdrzucaSciezkeZeZnakiemZapytania(t *testing.T) {
	if _, err := Otworz(filepath.Join(t.TempDir(), "dane?x.sqlite")); err == nil {
		t.Fatal("ścieżka z „?” powinna być odrzucona")
	}
}

// Kontrola kluczy obcych czyta wyniki z NULL-ami bez błędu skanowania (B-14).
func TestSprawdzKluczeObceNaCzystejBazie(t *testing.T) {
	baza, err := Otworz(filepath.Join(t.TempDir(), "dane.sqlite"))
	if err != nil {
		t.Fatalf("Otworz: %v", err)
	}
	defer baza.Zamknij()
	naruszenia, err := baza.sprawdzKluczeObce()
	if err != nil || len(naruszenia) != 0 {
		t.Fatalf("czysta baza: %v, %v", naruszenia, err)
	}
}
