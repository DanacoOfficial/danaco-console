// Odpowiedzialność pliku: jedno wywołanie programu z katalogu na danaco-nexus narzędziem `uruchom`
// serwera MCP — od przygotowania katalogu pośredniego po odbiór wyjść i tłumaczenie wyniku na kształt
// wołania lokalnego.
package zewnetrzne

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"danacoconsole/server/internal/session"
)

const (
	jednoczesneWywolaniaToru = 8
	zapasNaPrzesylToru       = 3 * time.Minute
	najkrotszyLimitToru      = 10
)

var wynikZadania = regexp.MustCompile(`^Zadanie (\S+) na (\S+) \((?:zdalnie|lokalnie)\): kod wyjścia (-?\d+), czas ([0-9.]+) s\.`)

type tor struct {
	ustawienia UstawieniaToru
	klient     *klientMcp
	wykaz      *wykazProgramow
	semafor    chan struct{}
}

func nowyTor(u UstawieniaToru) *tor {
	klient := nowyKlientMcp(u)
	t := &tor{
		ustawienia: u, klient: klient,
		wykaz:   nowyWykazProgramow(klient),
		semafor: make(chan struct{}, jednoczesneWywolaniaToru),
	}
	t.wykaz.rozgrzej()
	return t
}

func (t *tor) zamknij() {
	t.klient.zamknij()
}

// NiedostepnoscToru zwraca odmowę, gdy tor jest włączony, a serwer programów nie odpowiada; wołający, który bez
// programów oddałby wynik „nic nie znaleziono", odmawia wtedy zamiast udawać czysty wynik.
func NiedostepnoscToru() error {
	t := aktywnyTor.Load()
	if t == nil {
		return nil
	}
	ctx, anuluj := context.WithTimeout(context.Background(), czasPierwszegoWykazu)
	defer anuluj()
	if _, err := t.wykaz.nazwyProgramow(ctx); err != nil {
		return t.odmowaDostepu(err)
	}
	return nil
}

func (t *tor) stoi(ctx context.Context, n Narzedzie) bool {
	stoi, err := t.wykaz.Stoi(ctx, n.Nexus)
	return err == nil && stoi
}

func (t *tor) wolaj(ctx context.Context, zasady session.Zasady, obszar session.Obszar,
	n Narzedzie, argumenty []string, katalog string, limit time.Duration) (Wynik, error) {

	if limit <= 0 {
		return Wynik{}, errors.New("arsenał: uruchomienie " + n.Nazwa +
			" bez granicy czasu odrzucone — przetwarzanie bez granicy wisiałoby bez końca; " +
			"naprawa: podać dodatnią granicę czasu przy wywołaniu")
	}
	stoi, err := t.wykaz.Stoi(ctx, n.Nexus)
	if err != nil {
		return Wynik{}, &BrakNarzedzia{Narzedzie: n, Przyczyna: t.odmowaDostepu(err)}
	}
	if !stoi {
		return Wynik{}, &BrakNarzedzia{Narzedzie: n, Przyczyna: odmowaPozaKatalogiem(n)}
	}
	dopuszczone, err := session.SprawdzPolecenie(zasady, obszar,
		session.Polecenie{Program: n.Nexus, Argumenty: argumenty, Katalog: katalog})
	if err != nil {
		return Wynik{}, err
	}

	select {
	case t.semafor <- struct{}{}:
		defer func() { <-t.semafor }()
	case <-ctx.Done():
		return Wynik{}, ctx.Err()
	}
	return t.wykonaj(ctx, n, dopuszczone, limit)
}

func (t *tor) wykonaj(ctx context.Context, n Narzedzie, polecenie session.Polecenie, limit time.Duration) (Wynik, error) {
	korzen, err := os.MkdirTemp("", "danaco-tor-")
	if err != nil {
		return Wynik{}, errors.New("arsenał: nie można założyć katalogu pośredniego dla " + n.Nazwa + ": " + err.Error())
	}
	defer os.RemoveAll(korzen)

	plan, err := zbudujPlan(specyfikacje[n.Nexus], polecenie.Argumenty, polecenie.Katalog, korzen)
	if err != nil {
		return Wynik{}, errors.New("arsenał: nie można przygotować plików dla " + n.Nazwa + ": " + err.Error())
	}
	if err := os.WriteFile(filepath.Join(korzen, "we", "argumenty"), plan.plikArgumentow(), 0o600); err != nil {
		return Wynik{}, errors.New("arsenał: nie można zapisać argumentów dla " + n.Nazwa + ": " + err.Error())
	}

	kod, tekst, err := t.uruchom(ctx, szablonProgramu(n.Nexus, len(plan.wyjscia), plan.cd, plan.stdin), korzen, limit)
	if err != nil {
		return Wynik{}, &BrakNarzedzia{Narzedzie: n, Przyczyna: t.odmowaDostepu(err)}
	}
	if kod < 0 {
		return Wynik{}, errors.New("arsenał: " + n.Nazwa + " nie wykonał się na serwerze programów: " + tekst)
	}
	return t.zbierz(n, plan, korzen, kod, limit)
}

func (t *tor) zbierz(n Narzedzie, plan *planWywolania, korzen string, kod int, limit time.Duration) (Wynik, error) {
	wyjscie, _ := os.ReadFile(filepath.Join(korzen, "wy", "_meta", "wyjscie"))
	diagnostyka, _ := os.ReadFile(filepath.Join(korzen, "wy", "_meta", "diagnostyka"))
	korzenWe, _ := os.ReadFile(filepath.Join(korzen, "wy", "_meta", "we"))
	we := strings.TrimSpace(string(korzenWe))
	wy := filepath.Join(filepath.Dir(we), "wy")
	if we != "" {
		diagnostyka = plan.odwroc(diagnostyka, we, wy)
		if utf8.Valid(wyjscie) && !bytes.Contains(wyjscie, []byte{0}) {
			wyjscie = plan.odwroc(wyjscie, we, wy)
		}
	}
	if err := plan.odbierzWyjscia(); err != nil {
		return Wynik{}, errors.New("arsenał: nie można odłożyć wyników " + n.Nazwa + ": " + err.Error())
	}
	wynik := Wynik{Wyjscie: wyjscie, Diagnostyka: string(diagnostyka)}
	switch kod {
	case 0:
		return wynik, nil
	case 124:
		return wynik, errors.New("arsenał: " + n.Nazwa + " przerwany — przekroczona granica czasu " + limit.String() +
			"; naprawa: podnieść granicę czasu albo podać mniejszy materiał")
	}
	return wynik, errors.New("arsenał: " + n.Nazwa + " zakończył się niepowodzeniem: exit status " +
		strconv.Itoa(kod) + opisDiagnostyki(wynik.Diagnostyka))
}

// Kod ujemny oznacza, że zadanie nie wykonało się na serwerze programów, a tekst niesie jego odpowiedź.
func (t *tor) uruchom(ctx context.Context, szablon, korzen string, limit time.Duration) (int, string, error) {
	sekundy := int(math.Ceil(limit.Seconds()))
	if sekundy < najkrotszyLimitToru {
		sekundy = najkrotszyLimitToru
	}
	tekst, err := t.klient.wolajNarzedzie(ctx, "uruchom", map[string]any{
		"polecenie": szablon,
		"pliki":     []string{filepath.Join(korzen, "we")},
		"wyniki_do": filepath.Join(korzen, "wy"),
		"limit_s":   sekundy,
	}, limit+zapasNaPrzesylToru)
	if err != nil {
		return 0, "", err
	}
	trafienie := wynikZadania.FindStringSubmatch(tekst)
	if trafienie == nil {
		if strings.HasPrefix(tekst, "Polecenie używa programów spoza przydziału") {
			return 0, "", errors.New(tekst)
		}
		return 0, "", errors.New("serwer programów odpowiedział: " + skrocTekst(tekst, 400))
	}
	if strings.Contains(tekst, "UWAGA: pobieranie wyników nie powiodło się") {
		return -1, skrocTekst(tekst, 400), nil
	}
	kod, _ := strconv.Atoi(trafienie[3])
	return kod, tekst, nil
}

// Odpowiedź serwera programów w innym kształcie niż „Zadanie …" znaczy, że zadanie nie ruszyło.
func (t *tor) odmowaDostepu(err error) error {
	return fmt.Errorf("arsenał: nie można połączyć się z serwerem programów (danaco-nexus) — %v; "+
		"naprawa: sprawdzić łączność z danaco-nexus i klucz SSH konta usługi, a gdy serwer MCP nie startuje — zmienną %s",
		err, ZmiennaSerwerProgramow)
}

func odmowaPozaKatalogiem(n Narzedzie) error {
	return errors.New("arsenał: program " + n.Nexus + " (" + n.Nazwa + ") nie jest dostępny w katalogu programów " +
		"na danaco-nexus; naprawa: dopisać go do przydziału miejsca konsoli albo dodać do katalogu")
}

func skrocTekst(tekst string, granica int) string {
	tekst = strings.TrimSpace(tekst)
	if len(tekst) <= granica {
		return tekst
	}
	return tekst[:granica] + "…"
}

func szablonProgramu(program string, wyjscia int, katalog string, stdin bool) string {
	var szablon strings.Builder
	szablon.WriteString(`mkdir -p "$WY/_meta"`)
	for i := 0; i < wyjscia; i++ {
		szablon.WriteString(` "$WY/o` + strconv.Itoa(i) + `"`)
	}
	szablon.WriteString(`; echo "$WE" > "$WY/_meta/we"; mapfile -d '' -t A < "$WE/we/argumenty"; `)
	szablon.WriteString(`for i in "${!A[@]}"; do a=${A[i]}; a=${a//$'\036WE\036'/$WE}; a=${a//$'\036WY\036'/$WY}; A[i]=$a; done; `)
	if katalog != "" {
		szablon.WriteString(`cd "$WE/` + filepath.ToSlash(katalog) + `"; `)
	}
	if stdin {
		szablon.WriteString(program + ` "${A[@]:1}" < "${A[0]}" > "$WY/_meta/wyjscie" 2> "$WY/_meta/diagnostyka"; exit $?`)
	} else {
		szablon.WriteString(program + ` "${A[@]}" > "$WY/_meta/wyjscie" 2> "$WY/_meta/diagnostyka"; exit $?`)
	}
	return szablon.String()
}
