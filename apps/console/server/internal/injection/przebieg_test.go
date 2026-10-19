package injection

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

// zapiszSkrypt zakłada wykonywalny skrypt powłoki udający program kanału.
func zapiszSkrypt(t *testing.T, tresc string) string {
	t.Helper()
	sciezka := filepath.Join(t.TempDir(), "claude")
	if err := os.WriteFile(sciezka, []byte("#!/bin/sh\n"+tresc), 0o755); err != nil {
		t.Fatal(err)
	}
	return sciezka
}

func TestSkrocNieRozlupujeZnakuUtf8(t *testing.T) {
	// Jeden znak ASCII z przodu przesuwa litery tak, że granica 2000 trafia w środek „ą".
	wynik := skroc("x" + strings.Repeat("ą", 2000))
	if !utf8.ValidString(wynik) || !strings.HasSuffix(wynik, "…") {
		t.Fatalf("skrócona treść nie jest poprawnym UTF-8 z wielokropkiem: %q", wynik[len(wynik)-8:])
	}
}

// Wiersz strumienia ponad granicę przerywa czytanie, ale proces dalej pisze w
// potok, z którego nikt już nie czyta. Przebieg musi go ubić, zamiast czekać na
// jego koniec aż do odwołania kontekstu.
func TestPrzebiegUbijaProcesPoPrzerwanymCzytaniu(t *testing.T) {
	if _, err := os.Stat("/bin/sh"); err != nil {
		t.Skip("brak /bin/sh")
	}
	poprzednia := granicaLiniiStrumienia
	granicaLiniiStrumienia = 1 << 20
	t.Cleanup(func() { granicaLiniiStrumienia = poprzednia })

	program := zapiszSkrypt(t, "head -c 3000000 /dev/zero | tr '\\0' x\nexec sleep 60\n")
	kontekst, odwolaj := context.WithTimeout(context.Background(), 40*time.Second)
	defer odwolaj()

	poczatek := time.Now()
	strumien := make(chan Fragment, 16)
	_, err := wykonajPrzebieg(kontekst, Zapytanie{
		IdOkna: "okno", IdWiadomosci: "wiadomosc", Tekst: "ping",
		Ustawienia: Ustawienia{Program: program},
	}, Konto{}, 1, "", strumien)
	if err == nil {
		t.Fatal("oczekiwano błędu przekroczenia wiersza strumienia")
	}
	if uplynelo := time.Since(poczatek); uplynelo > 15*time.Second {
		t.Fatalf("przebieg wisiał %v na procesie, który przestał być czytany", uplynelo)
	}
}
