// Odpowiedzialność pliku: przygotowanie jednego wywołania programu na danaco-nexus — rozbiór argumentów
// na wejścia, wyjścia i resztę, wystawienie wejść w katalogu pośrednim oraz odebranie wyjść po wykonaniu.
package zewnetrzne

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

const (
	znacznikWe = "\x1eWE\x1e"
	znacznikWy = "\x1eWY\x1e"
)

var (
	przedrostekAdresu   = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9]*:(?://)?)(/.*)$`)
	przyrostekKlatki    = regexp.MustCompile(`\[[0-9,\-]*\]$`)
	sciezkaWApostrofach = regexp.MustCompile(`'(/[^']+)'`)
)

type wyjscieZadania struct {
	oryginal string
	katalog  bool
}

type podmianaSciezki struct {
	wzgledna string
	pelna    bool
	wy       bool
	oryginal string
}

type planWywolania struct {
	korzen    string
	argumenty []string
	wyjscia   []wyjscieZadania
	podmiany  []podmianaSciezki
	cd        string
	stdin     bool
}

type budowniczyPlanu struct {
	spec       specyfikacja
	katalog    string
	plan       *planWywolania
	wystawione map[string]string
	liczba     int
}

func zbudujPlan(spec specyfikacja, argumenty []string, katalog, korzen string) (*planWywolania, error) {
	plan := &planWywolania{korzen: korzen}
	b := &budowniczyPlanu{
		spec: spec, katalog: katalog, plan: plan,
		wystawione: map[string]string{},
	}
	if err := os.MkdirAll(filepath.Join(korzen, "we"), 0o700); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Join(korzen, "wy"), 0o700); err != nil {
		return nil, err
	}
	if spec.Przepisz != nil {
		argumenty = spec.Przepisz(argumenty)
	}
	if spec.WysylajKatalog && katalog != "" {
		plan.cd = filepath.Join("we", "kat")
		if err := wystaw(katalog, filepath.Join(korzen, plan.cd)); err != nil {
			return nil, err
		}
	}
	argumenty, plikStdin := wydzielStdin(spec, argumenty)
	if plikStdin != "" {
		nowy, err := b.argument(plikStdin, "", false)
		if err != nil {
			return nil, err
		}
		plan.argumenty = append(plan.argumenty, nowy)
		plan.stdin = true
	}
	poprzedni := ""
	for i, argument := range argumenty {
		nowy, err := b.argument(argument, poprzedni, spec.OstatniWyjscie && i == len(argumenty)-1)
		if err != nil {
			return nil, err
		}
		b.plan.argumenty = append(b.plan.argumenty, nowy)
		poprzedni = argument
	}
	return b.plan, nil
}

// Program, który czyta tekst ze standardowego wejścia zamiast z opcji pliku, dostaje plik jako stdin.
func wydzielStdin(spec specyfikacja, argumenty []string) ([]string, string) {
	for i := 0; i+1 < len(argumenty); i++ {
		for _, opcja := range spec.StdinZOpcji {
			if argumenty[i] == opcja {
				reszta := append(append([]string(nil), argumenty[:i]...), argumenty[i+2:]...)
				return reszta, argumenty[i+1]
			}
		}
	}
	return argumenty, ""
}

func (b *budowniczyPlanu) argument(argument, poprzedni string, ostatni bool) (string, error) {
	if b.spec.SciezkiWCudzyslowach {
		return b.przepiszCudzyslowy(argument)
	}
	poczatek, token, wyjsciePrzedrostka := b.rozbij(argument)
	if token == "" {
		return argument, nil
	}
	wyjscie := wyjsciePrzedrostka || ostatni || b.spec.opcjaWyjscia(poprzedni)
	adres, sciezka := "", token
	if trafienie := przedrostekAdresu.FindStringSubmatch(token); trafienie != nil {
		adres, sciezka = trafienie[1], trafienie[2]
	}
	klatka := przyrostekKlatki.FindString(sciezka)
	sciezka = strings.TrimSuffix(sciezka, klatka)

	if !filepath.IsAbs(sciezka) {
		return argument, b.wejscieWzgledne(argument, sciezka)
	}
	sciezka = filepath.Clean(sciezka)
	if strings.HasPrefix(sciezka, korzenNexusa) {
		return argument, nil
	}
	nowa, zmieniono, err := b.sciezkaBezwzgledna(sciezka, wyjscie)
	if err != nil || !zmieniono {
		return argument, err
	}
	return poczatek + adres + nowa + klatka, nil
}

// Polecenie powłoki programu niesie ścieżki w apostrofach wewnątrz jednego argumentu.
func (b *budowniczyPlanu) przepiszCudzyslowy(argument string) (string, error) {
	var blad error
	wynik := sciezkaWApostrofach.ReplaceAllStringFunc(argument, func(trafienie string) string {
		sciezka := trafienie[1 : len(trafienie)-1]
		if _, err := os.Stat(sciezka); blad != nil || err != nil {
			return trafienie
		}
		wystawiona, err := b.wystawWejscie(sciezka)
		if err != nil {
			blad = err
			return trafienie
		}
		return "'" + znacznikWe + "/" + wystawiona + "'"
	})
	return wynik, blad
}

// Opcja z wartością po „=" i opcja sklejona z przedrostkiem z specyfikacji niosą ścieżkę w drugiej części;
// opcja bez wartości nie jest ścieżką.
func (b *budowniczyPlanu) rozbij(argument string) (poczatek, token string, wyjscie bool) {
	if !strings.HasPrefix(argument, "-") {
		return "", argument, false
	}
	for _, przedrostek := range b.spec.PrzedrostkiWyjscia {
		if strings.HasPrefix(argument, przedrostek) && len(argument) > len(przedrostek) {
			return przedrostek, argument[len(przedrostek):], true
		}
	}
	if i := strings.Index(argument, "="); i > 0 {
		return argument[:i+1], argument[i+1:], false
	}
	return "", "", false
}

func (b *budowniczyPlanu) wejscieWzgledne(argument, sciezka string) error {
	if !b.spec.SciezkiWzgledne || b.katalog == "" || strings.HasPrefix(argument, "-") || sciezka == "" {
		return nil
	}
	pelna := filepath.Join(b.katalog, sciezka)
	if _, err := os.Stat(pelna); err != nil {
		return nil
	}
	b.plan.cd = filepath.Join("we", "kat")
	return wystaw(pelna, filepath.Join(b.plan.korzen, b.plan.cd, sciezka))
}

func (b *budowniczyPlanu) sciezkaBezwzgledna(sciezka string, wyjscie bool) (string, bool, error) {
	nazwa := filepath.Base(sciezka)
	if strings.ContainsAny(nazwa, "*?[") {
		rodzic := filepath.Dir(sciezka)
		if opis, err := os.Stat(rodzic); err != nil || !opis.IsDir() {
			return "", false, nil
		}
		wystawiona, err := b.wystawWejscie(rodzic)
		if err != nil {
			return "", false, err
		}
		return znacznikWe + "/" + wystawiona + "/" + nazwa, true, nil
	}
	opis, err := os.Stat(sciezka)
	switch {
	case err == nil && wyjscie:
		return b.zarejestrujWyjscie(sciezka, opis.IsDir()), true, nil
	case err == nil:
		wystawiona, err := b.wystawWejscie(sciezka)
		if err != nil {
			return "", false, err
		}
		return znacznikWe + "/" + wystawiona, true, nil
	}
	if rodzic, blad := os.Stat(filepath.Dir(sciezka)); blad == nil && rodzic.IsDir() {
		return b.zarejestrujWyjscie(sciezka, false), true, nil
	}
	return "", false, nil
}

// Zwraca ścieżkę względem katalogu „we" wystawionego na nexusie; to samo wejście użyte dwa razy jedzie raz.
func (b *budowniczyPlanu) wystawWejscie(sciezka string) (string, error) {
	if wystawiona, jest := b.wystawione[sciezka]; jest {
		return wystawiona, nil
	}
	b.liczba++
	numer := strconv.Itoa(b.liczba)
	wzgledna := filepath.Join("we", numer, filepath.Base(sciezka))
	if err := wystaw(sciezka, filepath.Join(b.plan.korzen, wzgledna)); err != nil {
		return "", err
	}
	b.wystawione[sciezka] = wzgledna
	b.plan.podmiany = append(b.plan.podmiany, podmianaSciezki{wzgledna: wzgledna, pelna: true, oryginal: sciezka})

	rodzenstwo := filepath.Dir(sciezka)
	if b.spec.SasiedniePy && strings.HasSuffix(sciezka, ".py") {
		if err := b.wystawRodzenstwoPy(rodzenstwo, sciezka, filepath.Join(b.plan.korzen, "we", numer)); err != nil {
			return "", err
		}
	}
	if len(b.spec.KluczeJson) > 0 && strings.HasSuffix(strings.ToLower(sciezka), ".json") {
		if err := b.przepiszZlecenieJson(sciezka, numer); err != nil {
			return "", err
		}
	}
	return filepath.ToSlash(wzgledna), nil
}

func (b *budowniczyPlanu) wystawRodzenstwoPy(katalog, wlasny, cel string) error {
	wpisy, err := os.ReadDir(katalog)
	if err != nil {
		return err
	}
	for _, wpis := range wpisy {
		pelna := filepath.Join(katalog, wpis.Name())
		if wpis.IsDir() || pelna == wlasny || !strings.HasSuffix(wpis.Name(), ".py") {
			continue
		}
		if err := wystaw(pelna, filepath.Join(cel, wpis.Name())); err != nil {
			return err
		}
	}
	return nil
}

// Ścieżki obrazów w zleceniu zamieniają się na względne wobec katalogu zlecenia, więc program na nexusie
// startuje w tym katalogu; odpowiedź programu odwraca podmianę po nazwie względnej.
func (b *budowniczyPlanu) przepiszZlecenieJson(sciezka, numer string) error {
	tresc, err := os.ReadFile(sciezka)
	if err != nil {
		return err
	}
	var zlecenie map[string]any
	if json.Unmarshal(tresc, &zlecenie) != nil {
		return nil
	}
	zmieniono := false
	for _, klucz := range b.spec.KluczeJson {
		lista, jest := zlecenie[klucz].([]any)
		if !jest {
			continue
		}
		for m, element := range lista {
			plik, czyTekst := element.(string)
			if !czyTekst || !filepath.IsAbs(plik) {
				continue
			}
			if opis, err := os.Stat(plik); err != nil || opis.IsDir() {
				continue
			}
			wzgledna := filepath.ToSlash(filepath.Join("pliki", strconv.Itoa(m)+"-"+filepath.Base(plik)))
			if err := wystaw(plik, filepath.Join(b.plan.korzen, "we", numer, filepath.FromSlash(wzgledna))); err != nil {
				return err
			}
			b.plan.podmiany = append(b.plan.podmiany, podmianaSciezki{wzgledna: wzgledna, oryginal: plik})
			lista[m] = wzgledna
			zmieniono = true
		}
	}
	if !zmieniono {
		return nil
	}
	nowa, err := json.Marshal(zlecenie)
	if err != nil {
		return err
	}
	b.plan.cd = filepath.Join("we", numer)
	return os.WriteFile(filepath.Join(b.plan.korzen, "we", numer, filepath.Base(sciezka)), nowa, 0o600)
}

func (b *budowniczyPlanu) zarejestrujWyjscie(sciezka string, katalog bool) string {
	numer := len(b.plan.wyjscia)
	b.plan.wyjscia = append(b.plan.wyjscia, wyjscieZadania{oryginal: sciezka, katalog: katalog})
	miejsce := "o" + strconv.Itoa(numer)
	if katalog {
		return znacznikWy + "/" + miejsce
	}
	b.plan.podmiany = append(b.plan.podmiany, podmianaSciezki{
		wzgledna: miejsce + "/" + filepath.Base(sciezka), pelna: true, wy: true, oryginal: sciezka,
	})
	return znacznikWy + "/" + miejsce + "/" + filepath.Base(sciezka)
}

func (p *planWywolania) plikArgumentow() []byte {
	var bufor bytes.Buffer
	for _, argument := range p.argumenty {
		bufor.WriteString(argument)
		bufor.WriteByte(0)
	}
	return bufor.Bytes()
}

// Odwraca podmianę ścieżek w tekście wyjścia i diagnostyki: program widział ścieżki z nexusa, a wołający
// zna tylko własne.
func (p *planWywolania) odwroc(tekst []byte, korzenWe, korzenWy string) []byte {
	podmiany := append([]podmianaSciezki(nil), p.podmiany...)
	sort.SliceStable(podmiany, func(i, j int) bool { return len(podmiany[i].wzgledna) > len(podmiany[j].wzgledna) })
	for _, podmiana := range podmiany {
		szukane := podmiana.wzgledna
		if podmiana.pelna {
			szukane = korzenWe + "/" + podmiana.wzgledna
			if podmiana.wy {
				szukane = korzenWy + "/" + podmiana.wzgledna
			}
		}
		tekst = bytes.ReplaceAll(tekst, []byte(szukane), []byte(podmiana.oryginal))
	}
	return tekst
}

func (p *planWywolania) odbierzWyjscia() error {
	for numer, wyjscie := range p.wyjscia {
		zrodlo := filepath.Join(p.korzen, "wy", "o"+strconv.Itoa(numer))
		cel := filepath.Dir(wyjscie.oryginal)
		if wyjscie.katalog {
			cel = wyjscie.oryginal
		}
		if err := os.MkdirAll(cel, 0o755); err != nil {
			return err
		}
		wpisy, err := os.ReadDir(zrodlo)
		if err != nil {
			continue
		}
		for _, wpis := range wpisy {
			if err := przenies(filepath.Join(zrodlo, wpis.Name()), filepath.Join(cel, wpis.Name())); err != nil {
				return err
			}
		}
	}
	return nil
}

func wystaw(zrodlo, cel string) error {
	opis, err := os.Stat(zrodlo)
	if err != nil {
		return err
	}
	if opis.IsDir() {
		if err := os.MkdirAll(cel, 0o700); err != nil {
			return err
		}
		wpisy, err := os.ReadDir(zrodlo)
		if err != nil {
			return err
		}
		for _, wpis := range wpisy {
			if err := wystaw(filepath.Join(zrodlo, wpis.Name()), filepath.Join(cel, wpis.Name())); err != nil {
				return err
			}
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(cel), 0o700); err != nil {
		return err
	}
	if rozwiazana, err := filepath.EvalSymlinks(zrodlo); err == nil && os.Link(rozwiazana, cel) == nil {
		return nil
	}
	return kopiujPlik(zrodlo, cel, 0o600)
}

func kopiujPlik(zrodlo, cel string, prawa os.FileMode) error {
	wejscie, err := os.Open(zrodlo)
	if err != nil {
		return err
	}
	defer wejscie.Close()
	wyjscie, err := os.OpenFile(cel, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, prawa)
	if err != nil {
		return err
	}
	if _, err := io.Copy(wyjscie, wejscie); err != nil {
		wyjscie.Close()
		return err
	}
	return wyjscie.Close()
}

func przenies(zrodlo, cel string) error {
	if err := os.RemoveAll(cel); err != nil {
		return fmt.Errorf("nie można zastąpić %s: %w", cel, err)
	}
	if err := os.Rename(zrodlo, cel); err == nil {
		return nil
	}
	if err := skopiujDrzewo(zrodlo, cel); err != nil {
		return err
	}
	return os.RemoveAll(zrodlo)
}

func skopiujDrzewo(zrodlo, cel string) error {
	opis, err := os.Stat(zrodlo)
	if err != nil {
		return err
	}
	if !opis.IsDir() {
		return kopiujPlik(zrodlo, cel, opis.Mode().Perm())
	}
	if err := os.MkdirAll(cel, 0o755); err != nil {
		return err
	}
	wpisy, err := os.ReadDir(zrodlo)
	if err != nil {
		return err
	}
	for _, wpis := range wpisy {
		if err := skopiujDrzewo(filepath.Join(zrodlo, wpis.Name()), filepath.Join(cel, wpis.Name())); err != nil {
			return err
		}
	}
	return nil
}
