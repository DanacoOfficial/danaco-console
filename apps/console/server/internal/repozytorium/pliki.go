// Czynności plikowe drzewa projektu sprowadzają każde wskazanie Operatora do
// ścieżki wewnątrz katalogu roboczego okna i odmawiają, gdy wskazanie z niego
// wychodzi.
package repozytorium

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ErrPozaObszarem mówi, że dane wskazanie ścieżki wychodzi poza katalog
// roboczy tego okna projektu programistycznego.
var ErrPozaObszarem = errors.New("ścieżka wychodzi poza katalog roboczy okna")

// ErrJuzIstnieje mówi, że w miejscu docelowym tej czynności plikowej coś już
// wcześniej leży na dysku serwera.
var ErrJuzIstnieje = errors.New("w miejscu docelowym już coś leży")

// korzenRozwiniety oddaje bezwzględną ścieżkę korzenia z rozwiniętymi dowiązaniami —
// ścieżki z wObszarze leżą pod nim, więc względność liczy się od niego (C-N05).
func korzenRozwiniety(korzen string) (string, error) {
	korzenPelny, err := filepath.Abs(korzen)
	if err != nil {
		return "", fmt.Errorf("katalog roboczy %s: %w", korzen, err)
	}
	if rozwiniety, err := filepath.EvalSymlinks(korzenPelny); err == nil {
		korzenPelny = rozwiniety
	}
	return korzenPelny, nil
}

// wObszarze sprowadza wskazanie względne do ścieżki bezwzględnej w katalogu
// roboczym i pilnuje, żeby z niego nie wyszła.
func wObszarze(korzen, wskazanie string) (string, error) {
	korzenPelny, err := korzenRozwiniety(korzen)
	if err != nil {
		return "", err
	}

	oczyszczone := filepath.Clean(filepath.FromSlash(strings.TrimSpace(wskazanie)))
	if oczyszczone == "." || oczyszczone == string(filepath.Separator) {
		return "", ErrPozaObszarem
	}
	if filepath.IsAbs(oczyszczone) {
		return "", ErrPozaObszarem
	}
	pelna := filepath.Join(korzenPelny, oczyszczone)

	// Dowiązania rozwija się po najbliższym istniejącym przodku ścieżki: katalog
	// nadrzędny, którego jeszcze nie ma, nie może wyłączać kontroli.
	rozwiniety, err := rozwinPrzodka(pelna)
	if err != nil {
		return "", ErrPozaObszarem
	}
	if !wKorzeniu(korzenPelny, rozwiniety) {
		return "", ErrPozaObszarem
	}
	if !wKorzeniu(korzenPelny, pelna) {
		return "", ErrPozaObszarem
	}
	return pelna, nil
}

// wKorzeniu mówi, czy ścieżka jest korzeniem albo leży w nim (porównanie po
// członach, bez rozwijania dowiązań).
func wKorzeniu(korzen, sciezka string) bool {
	wzgledna, err := filepath.Rel(korzen, sciezka)
	if err != nil {
		return false
	}
	return wzgledna != ".." && !strings.HasPrefix(wzgledna, ".."+string(filepath.Separator))
}

// rozwinPrzodka rozwija dowiązania najbliższego istniejącego przodka ścieżki
// (albo jej samej) i dokleja nieistniejący ogon. Dowiązanie wiszące (istnieje,
// ale nie da się go rozwinąć) jest błędem: nie wiadomo, dokąd by prowadziło.
func rozwinPrzodka(sciezka string) (string, error) {
	ogon := ""
	biezaca := sciezka
	for {
		if _, err := os.Lstat(biezaca); err == nil {
			rozwiniety, err := filepath.EvalSymlinks(biezaca)
			if err != nil {
				return "", err
			}
			return filepath.Join(rozwiniety, ogon), nil
		} else if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		nadrzedna := filepath.Dir(biezaca)
		if nadrzedna == biezaca {
			return "", ErrPozaObszarem
		}
		ogon = filepath.Join(filepath.Base(biezaca), ogon)
		biezaca = nadrzedna
	}
}

// Zaloz zakłada plik albo katalog w katalogu roboczym okna; katalogi pośrednie
// powstają same, plik istniejący nie jest nadpisywany.
func Zaloz(korzen, sciezka string, katalog bool) error {
	pelna, err := wObszarze(korzen, sciezka)
	if err != nil {
		return err
	}
	if _, err := os.Lstat(pelna); err == nil {
		return ErrJuzIstnieje
	}
	if katalog {
		if err := os.MkdirAll(pelna, 0o755); err != nil {
			return fmt.Errorf("założenie katalogu %s: %w", sciezka, err)
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(pelna), 0o755); err != nil {
		return fmt.Errorf("założenie katalogu nadrzędnego dla %s: %w", sciezka, err)
	}
	plik, err := os.OpenFile(pelna, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("założenie pliku %s: %w", sciezka, err)
	}
	return plik.Close()
}

// ZmienNazwe zmienia nazwę węzła bez zmiany jego miejsca.
//
// Nowa nazwa jest nazwą, nie ścieżką: zmiana nazwy, która przy okazji przenosi
// plik do innego katalogu, jest przeniesieniem — a przeniesienie ma własną
// czynność i własny wykaz w odpowiedzi.
func ZmienNazwe(korzen, sciezka, nowaNazwa string) (string, error) {
	nowaNazwa = strings.TrimSpace(nowaNazwa)
	if nowaNazwa == "" || strings.ContainsAny(nowaNazwa, `/\`) {
		return "", fmt.Errorf("nowa nazwa %q jest ścieżką, a nie nazwą; "+
			"do przeniesienia służy developer.file.move", nowaNazwa)
	}
	pelna, err := wObszarze(korzen, sciezka)
	if err != nil {
		return "", err
	}
	if _, err := os.Lstat(pelna); err != nil {
		return "", fmt.Errorf("węzeł %s nie istnieje", sciezka)
	}
	docelowa := filepath.Join(filepath.Dir(pelna), nowaNazwa)
	if _, err := os.Lstat(docelowa); err == nil {
		return "", ErrJuzIstnieje
	}
	if err := os.Rename(pelna, docelowa); err != nil {
		return "", fmt.Errorf("zmiana nazwy %s: %w", sciezka, err)
	}
	korzenPelny, _ := korzenRozwiniety(korzen)
	wzgledna, err := filepath.Rel(korzenPelny, docelowa)
	if err != nil {
		return nowaNazwa, nil
	}
	return filepath.ToSlash(wzgledna), nil
}

// Usun usuwa wskazane węzły drzewa i oddaje te, które naprawdę usunięto;
// wykaz usuniętych jest wykazem skutku, nie zamiaru.
func Usun(korzen string, sciezki []string) ([]string, error) {
	usuniete := make([]string, 0, len(sciezki))
	for _, sciezka := range sciezki {
		pelna, err := wObszarze(korzen, sciezka)
		if err != nil {
			return nil, err
		}
		if _, err := os.Lstat(pelna); err != nil {
			continue
		}
		if err := os.RemoveAll(pelna); err != nil {
			return nil, fmt.Errorf("usunięcie %s: %w", sciezka, err)
		}
		usuniete = append(usuniete, filepath.ToSlash(filepath.Clean(sciezka)))
	}
	sort.Strings(usuniete)
	return usuniete, nil
}

// Przenies przenosi węzły do wskazanego katalogu.
//
// Katalog docelowy musi istnieć: przeniesienie do katalogu, którego nie ma, jest
// zwykle literówką w nazwie, a założenie go po cichu zostawiłoby Operatora
// z plikami w miejscu, którego nie zna.
func Przenies(korzen string, sciezki []string, katalogDocelowy string) ([]string, error) {
	celPelny, err := wObszarze(korzen, katalogDocelowy)
	if err != nil {
		return nil, err
	}
	opis, err := os.Stat(celPelny)
	if err != nil || !opis.IsDir() {
		return nil, fmt.Errorf("katalog docelowy %s nie istnieje", katalogDocelowy)
	}

	korzenPelny, _ := korzenRozwiniety(korzen)
	przeniesione := make([]string, 0, len(sciezki))
	for _, sciezka := range sciezki {
		pelna, err := wObszarze(korzen, sciezka)
		if err != nil {
			return nil, err
		}
		if _, err := os.Lstat(pelna); err != nil {
			return nil, fmt.Errorf("węzeł %s nie istnieje", sciezka)
		}
		docelowa := filepath.Join(celPelny, filepath.Base(pelna))
		if docelowa == pelna {
			continue
		}
		if _, err := os.Lstat(docelowa); err == nil {
			return nil, fmt.Errorf("w katalogu %s już leży %s",
				katalogDocelowy, filepath.Base(pelna))
		}
		if err := os.Rename(pelna, docelowa); err != nil {
			return nil, fmt.Errorf("przeniesienie %s: %w", sciezka, err)
		}
		wzgledna, err := filepath.Rel(korzenPelny, docelowa)
		if err != nil {
			continue
		}
		przeniesione = append(przeniesione, filepath.ToSlash(wzgledna))
	}
	sort.Strings(przeniesione)
	return przeniesione, nil
}

// KorzenRoboczy oddaje katalog, w którym pracują czynności plikowe okna:
// korzeń repozytorium, a bez niego sam katalog.
func KorzenRoboczy(katalog string) (string, error) {
	if strings.TrimSpace(katalog) == "" {
		return "", fmt.Errorf("katalog roboczy okna nie jest wskazany")
	}
	if repo, err := Otworz(katalog); err == nil {
		if korzen, err := Korzen(repo); err == nil {
			return korzen, nil
		}
	}
	opis, err := os.Stat(katalog)
	if err != nil || !opis.IsDir() {
		return "", fmt.Errorf("katalog roboczy %s nie istnieje", katalog)
	}
	return katalog, nil
}
