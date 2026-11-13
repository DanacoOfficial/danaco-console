// Odpowiedzialność pliku: pytania o zasoby leżące na danaco-nexus poza wykazem poleceń — istnienie plików
// z wagami modeli i spis katalogu głosów; wynik pamięta się krótko, bo zasoby zmieniają się rzadko.
package zewnetrzne

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const czasWaznosciZasobow = 5 * time.Minute

type wpisZasobu struct {
	pobrano time.Time
	wartosc []string
}

var (
	pamiecZasobow    = map[string]wpisZasobu{}
	blokadaZasobow   sync.Mutex
	szablonIstnienia = `mkdir -p "$WY/_meta"; mapfile -d '' -t A < "$WE/we/argumenty"; ` +
		`for p in "${A[@]}"; do [ -e "$p" ] && echo "$p"; done > "$WY/_meta/wyjscie"; exit 0`
	szablonSpisu = `mkdir -p "$WY/_meta"; mapfile -d '' -t A < "$WE/we/argumenty"; ` +
		`for f in "${A[0]}"/*; do [ -e "$f" ] && echo "${f##*/}"; done > "$WY/_meta/wyjscie"; exit 0`
)

var errBezToru = errors.New("tor programów nie jest włączony")

// IstniejeNaNexusie mówi, które ze wskazanych ścieżek istnieją na danaco-nexus.
func IstniejeNaNexusie(ctx context.Context, sciezki ...string) (map[string]bool, error) {
	t := aktywnyTor.Load()
	if t == nil {
		return nil, errBezToru
	}
	klucz := "istnieje\x00" + strings.Join(sciezki, "\x00")
	istniejace, err := t.zasob(ctx, klucz, szablonIstnienia, sciezki)
	if err != nil {
		return nil, err
	}
	wynik := make(map[string]bool, len(sciezki))
	for _, sciezka := range istniejace {
		wynik[sciezka] = true
	}
	return wynik, nil
}

// PlikiNaNexusie oddaje nazwy wpisów katalogu na danaco-nexus w kolejności alfabetycznej.
func PlikiNaNexusie(ctx context.Context, katalog string) ([]string, error) {
	t := aktywnyTor.Load()
	if t == nil {
		return nil, errBezToru
	}
	return t.zasob(ctx, "spis\x00"+katalog, szablonSpisu, []string{katalog})
}

func (t *tor) zasob(ctx context.Context, klucz, szablon string, argumenty []string) ([]string, error) {
	blokadaZasobow.Lock()
	wpis, jest := pamiecZasobow[klucz]
	blokadaZasobow.Unlock()
	if jest && time.Since(wpis.pobrano) < czasWaznosciZasobow {
		return wpis.wartosc, nil
	}

	korzen, err := os.MkdirTemp("", "danaco-tor-zasob-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(korzen)
	if err := os.MkdirAll(filepath.Join(korzen, "we"), 0o700); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Join(korzen, "wy"), 0o700); err != nil {
		return nil, err
	}
	plan := &planWywolania{argumenty: argumenty}
	if err := os.WriteFile(filepath.Join(korzen, "we", "argumenty"), plan.plikArgumentow(), 0o600); err != nil {
		return nil, err
	}
	kod, tekst, err := t.uruchom(ctx, szablon, korzen, 2*time.Minute)
	if err != nil {
		return nil, t.odmowaDostepu(err)
	}
	if kod != 0 {
		return nil, errors.New("pytanie o zasoby nexusa nie powiodło się: " + tekst)
	}
	surowe, err := os.ReadFile(filepath.Join(korzen, "wy", "_meta", "wyjscie"))
	if err != nil {
		return nil, err
	}
	var wartosc []string
	for _, wiersz := range strings.Split(string(surowe), "\n") {
		if wiersz = strings.TrimSpace(wiersz); wiersz != "" {
			wartosc = append(wartosc, wiersz)
		}
	}
	blokadaZasobow.Lock()
	pamiecZasobow[klucz] = wpisZasobu{pobrano: time.Now(), wartosc: wartosc}
	blokadaZasobow.Unlock()
	return wartosc, nil
}
