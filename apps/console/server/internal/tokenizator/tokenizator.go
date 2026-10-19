// Pakiet tokenizator liczy żetony tekstu tak, jak liczy je model, żeby zajętość okna kontekstu była pomiarem, a nie oszacowaniem.
package tokenizator

import (
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/tiktoken-go/tokenizer"
)

// Licznik jest jednym słownikiem BPE wraz z jego nazwą, używanym do liczenia żetonów w każdym podanym tekście.
type Licznik struct {
	nazwa     string
	kodowanie tokenizer.Codec
}

// Metoda Nazwa oddaje nazwę słownika, którym policzono tekst; wchodzi do odpowiedzi kontraktu wprost dla czytelnika.
func (l Licznik) Nazwa() string { return l.nazwa }

// Metoda Policz zwraca liczbę żetonów danego tekstu policzoną słownikiem BPE przypisanym do tego licznika.
func (l Licznik) Policz(tekst string) int {
	if l.kodowanie == nil || tekst == "" {
		return 0
	}
	// Kodowanie BPE jednego długiego członu bez białych znaków (zapis base64,
	// zminimalizowany JSON, plik bez podziałów) rośnie z kwadratem długości:
	// 80 KB takiego tekstu liczy się kilka sekund, a megabajt — minuty. Dlatego
	// tekst idzie kawałkami, cięty tam, gdzie człon i tak się kończy.
	razem := 0
	for len(tekst) > 0 {
		kawalek, reszta := odetnijKawalek(tekst, granicaKawalka)
		razem += l.policzKawalek(kawalek)
		tekst = reszta
	}
	return razem
}

// policzKawalek liczy żetony jednego kawałka tekstu; kawałek, którego nie da się
// zakodować, liczy się jako zero, tak jak cały tekst przed podziałem na kawałki.
func (l Licznik) policzKawalek(kawalek string) int {
	zetony, _, err := l.kodowanie.Encode(kawalek)
	if err != nil {
		return 0
	}
	return len(zetony)
}

// granicaKawalka to rozmiar w bajtach, do którego tekst liczy się za jednym
// razem. Dla 4 KiB najgorszy przypadek (jeden człon bez przerw) kosztuje
// kilkanaście milisekund.
const granicaKawalka = 4 << 10

// odetnijKawalek odcina od tekstu początek nie dłuższy niż granica. Tnie
// bezpośrednio po znaku nowego wiersza albo tuż przed spacją — tam kończy się
// człon podziału wstępnego, więc liczba żetonów prawie się nie zmienia. Gdy
// kawałek nie ma żadnej takiej granicy, cięcie wypada na początku znaku UTF-8.
func odetnijKawalek(tekst string, granica int) (kawalek, reszta string) {
	if len(tekst) <= granica {
		return tekst, ""
	}
	okno := tekst[:granica]
	if i := strings.LastIndexByte(okno, '\n'); i > 0 {
		return tekst[:i+1], tekst[i+1:]
	}
	if i := strings.LastIndexByte(okno, ' '); i > 0 {
		return tekst[:i], tekst[i:]
	}
	ciecie := granica
	for ciecie > 0 && !utf8.RuneStart(tekst[ciecie]) {
		ciecie--
	}
	if ciecie == 0 {
		// Same bajty kontynuacji (niepoprawny UTF-8): cięcie na granicy, byle posuwać się naprzód.
		ciecie = granica
	}
	return tekst[:ciecie], tekst[ciecie:]
}

// pamiec trzyma słowniki już zbudowane. Budowa słownika to rozpakowanie
// kilkunastu megabajtów tablic — raz na proces, nie raz na żądanie.
var (
	zamek  sync.Mutex
	pamiec = map[tokenizer.Encoding]Licznik{}
)

// slownikiModeli wiąże przedrostek nazwy modelu ze słownikiem, którym ten model
// naprawdę liczy. Dopasowanie idzie po przedrostku, bo nazwy wersji rosną
// (`gpt-4o-2024-…`), a słownik zostaje ten sam.
var slownikiModeli = []struct {
	Przedrostek string
	Kodowanie   tokenizer.Encoding
}{
	{"gpt-4o", tokenizer.O200kBase},
	{"gpt-4.1", tokenizer.O200kBase},
	{"gpt-5", tokenizer.O200kBase},
	{"o4", tokenizer.O200kBase},
	{"o1", tokenizer.O200kBase},
	{"o3", tokenizer.O200kBase},
	{"gpt-4", tokenizer.Cl100kBase},
	{"gpt-3.5", tokenizer.Cl100kBase},
	{"text-embedding", tokenizer.Cl100kBase},
}

// slownikDomyslny jest brany dla modeli spoza wykazu, w tym dla modeli, których słownika nikt nie publikuje.
const slownikDomyslny = tokenizer.Cl100kBase

// Funkcja DlaModelu zwraca licznik właściwy nazwie modelu wskazanego jako argument tego wywołania funkcji.
func DlaModelu(model string) (Licznik, error) {
	nazwa := strings.ToLower(strings.TrimSpace(model))
	kodowanie := slownikDomyslny
	for _, wpis := range slownikiModeli {
		if strings.HasPrefix(nazwa, wpis.Przedrostek) {
			kodowanie = wpis.Kodowanie
			break
		}
	}
	return dlaKodowania(kodowanie)
}

// Funkcja dlaKodowania buduje albo oddaje z pamięci podręcznej licznik jednego wskazanego słownika kodowania.
func dlaKodowania(kodowanie tokenizer.Encoding) (Licznik, error) {
	zamek.Lock()
	defer zamek.Unlock()
	if licznik, jest := pamiec[kodowanie]; jest {
		return licznik, nil
	}
	kodek, err := tokenizer.Get(kodowanie)
	if err != nil {
		return Licznik{}, err
	}
	licznik := Licznik{nazwa: string(kodowanie), kodowanie: kodek}
	pamiec[kodowanie] = licznik
	return licznik, nil
}
