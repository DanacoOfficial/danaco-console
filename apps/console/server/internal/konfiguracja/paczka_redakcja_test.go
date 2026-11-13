package konfiguracja

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Pliki kopiowane do paczki .deb (apps/console/scripts/pakiet-serwera.sh) nie niosą adresów IP
// maszyn ani prywatnych adresów e-mail: paczka jest rozdawana poza zespołem, a jej treści nie
// da się potem cofnąć. Dopuszczone są adresy techniczne (pętla zwrotna, zakresy opisane w
// dokumentacji) oraz publiczne adresy kontaktowe produktu.
func TestPaczkaNieNiesieAdresowMaszynIPrywatnychMaili(t *testing.T) {
	korzenKonsoli := filepath.Join("..", "..", "..")
	korzenRepo := filepath.Join(korzenKonsoli, "..", "..")
	pliki := []string{
		filepath.Join(korzenRepo, "docs", "README.md"),
		filepath.Join(korzenRepo, "docs", "INSTALACJA-I-KONFIGURACJA.md"),
		filepath.Join(korzenRepo, "docs", "INSTRUKCJA-UZYTKOWANIA.md"),
	}
	drzewo := filepath.Join(korzenKonsoli, "packaging", "drzewo")
	if _, err := os.Stat(drzewo); err != nil {
		t.Skipf("brak drzewa paczki: %v", err)
	}
	_ = filepath.WalkDir(drzewo, func(sciezka string, wpis fs.DirEntry, err error) error {
		if err == nil && !wpis.IsDir() {
			pliki = append(pliki, sciezka)
		}
		return nil
	})

	adresIP := regexp.MustCompile(`\b(?:\d{1,3}\.){3}\d{1,3}\b`)
	poczta := regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}`)
	dozwoloneIP := []string{"127.", "0.0.0.0", "169.254.169.254", "100.64.0.0"}
	dozwolonaPoczta := map[string]bool{
		"support@danaco-group.pl": true, "noreply@danaco-group.pl": true, "konsola@firma.pl": true,
	}

	for _, plik := range pliki {
		tresc, err := os.ReadFile(plik)
		if err != nil {
			t.Errorf("plik paczki %s nieczytelny: %v", plik, err)
			continue
		}
		for _, ip := range adresIP.FindAllString(string(tresc), -1) {
			dozwolony := false
			for _, przedrostek := range dozwoloneIP {
				if strings.HasPrefix(ip, przedrostek) {
					dozwolony = true
				}
			}
			if !dozwolony {
				t.Errorf("%s niesie adres IP %s — zastąp go symbolem, np. <adres-maszyny-budujacej>", plik, ip)
			}
		}
		for _, adres := range poczta.FindAllString(string(tresc), -1) {
			if !dozwolonaPoczta[strings.ToLower(adres)] {
				t.Errorf("%s niesie adres e-mail %s — w paczce stoją wyłącznie publiczne adresy kontaktowe", plik, adres)
			}
		}
	}
}
