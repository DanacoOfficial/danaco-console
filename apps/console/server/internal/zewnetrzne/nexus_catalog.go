// Odpowiedzialność pliku: wykaz programów, które przydział miejsca konsoli dopuszcza na danaco-nexus.
// Wykaz jest sygnałem „funkcja dostępna" zamiast obecności pliku na dysku rdzenia; pobiera się go
// leniwie, odświeża w tle, a niedostępność nexusa nie blokuje wołającego dłużej niż jedno pobranie.
package zewnetrzne

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"sync"
	"time"
)

const (
	czasWaznosciWykazu   = 5 * time.Minute
	czasPierwszegoWykazu = 45 * time.Second
	odstepPonownejProby  = 15 * time.Second
)

var (
	wierszDzialu     = regexp.MustCompile(`(?m)^- ([A-Za-z0-9_-]+) \((\d+)\)`)
	wierszProgramu   = regexp.MustCompile(`(?m)^- ([A-Za-z0-9._+-]+)(?: \[skill opcjonalny\])?:`)
	errWykazNiepusty = errors.New("wykaz programów jest pusty — przydział miejsca nie dopuszcza żadnego programu")
)

type wykazProgramow struct {
	klient  *klientMcp
	mu      sync.Mutex
	nazwy   map[string]struct{}
	pobrano time.Time
	proba   time.Time
	blad    error
	wToku   chan struct{}
}

func nowyWykazProgramow(k *klientMcp) *wykazProgramow {
	return &wykazProgramow{klient: k}
}

// Stoi odpowiada, czy przydział dopuszcza program; błąd mówi, że wykazu nie udało się ustalić.
func (w *wykazProgramow) Stoi(ctx context.Context, nazwa string) (bool, error) {
	nazwy, err := w.nazwyProgramow(ctx)
	if err != nil {
		return false, err
	}
	_, jest := nazwy[nazwa]
	return jest, nil
}

func (w *wykazProgramow) nazwyProgramow(ctx context.Context) (map[string]struct{}, error) {
	w.mu.Lock()
	wiek := time.Since(w.pobrano)
	switch {
	case w.nazwy != nil && wiek < czasWaznosciWykazu:
		nazwy := w.nazwy
		w.mu.Unlock()
		return nazwy, nil
	case w.nazwy != nil && wiek < 2*czasWaznosciWykazu:
		nazwy := w.nazwy
		w.odswiezWTle()
		w.mu.Unlock()
		return nazwy, nil
	}
	if w.wToku == nil {
		if w.blad != nil && time.Since(w.proba) < odstepPonownejProby {
			blad := w.blad
			w.mu.Unlock()
			return nil, blad
		}
		w.odswiezWTle()
	}
	czekanie := w.wToku
	w.mu.Unlock()

	select {
	case <-czekanie:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.nazwy != nil && time.Since(w.pobrano) < 2*czasWaznosciWykazu {
		return w.nazwy, nil
	}
	return nil, w.blad
}

// Wywoływane pod w.mu.
func (w *wykazProgramow) odswiezWTle() {
	if w.wToku != nil {
		return
	}
	w.wToku = make(chan struct{})
	gotowe := w.wToku
	go func() {
		ctx, anuluj := context.WithTimeout(context.Background(), czasPierwszegoWykazu)
		defer anuluj()
		nazwy, err := w.pobierz(ctx)
		w.mu.Lock()
		w.proba = time.Now()
		w.blad = err
		if err == nil {
			w.nazwy = nazwy
			w.pobrano = w.proba
		}
		w.wToku = nil
		w.mu.Unlock()
		close(gotowe)
	}()
}

func (w *wykazProgramow) pobierz(ctx context.Context) (map[string]struct{}, error) {
	dzialy, err := w.klient.wolajNarzedzie(ctx, "dzialy", map[string]any{}, czasPierwszegoWykazu)
	if err != nil {
		return nil, err
	}
	nazwy := map[string]struct{}{}
	for _, trafienie := range wierszDzialu.FindAllStringSubmatch(dzialy, -1) {
		if trafienie[2] == "0" {
			continue
		}
		lista, err := w.klient.wolajNarzedzie(ctx, "lista", map[string]any{"dzial": trafienie[1]},
			czasPierwszegoWykazu)
		if err != nil {
			return nil, err
		}
		for _, program := range wierszProgramu.FindAllStringSubmatch(lista, -1) {
			nazwy[strings.TrimSpace(program[1])] = struct{}{}
		}
	}
	if len(nazwy) == 0 {
		return nil, errWykazNiepusty
	}
	return nazwy, nil
}

func (w *wykazProgramow) rozgrzej() {
	w.mu.Lock()
	w.odswiezWTle()
	w.mu.Unlock()
}
