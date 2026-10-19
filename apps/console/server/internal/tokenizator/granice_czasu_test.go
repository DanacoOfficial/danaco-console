package tokenizator

import (
	"strings"
	"testing"
)

// zapisujacyKodek udaje słownik i zapamiętuje, jak duże kawałki dostaje.
type zapisujacyKodek struct {
	najwiekszy, razem int
}

func (z *zapisujacyKodek) GetName() string { return "zapisujacy" }
func (z *zapisujacyKodek) Count(s string) (int, error) {
	z.Encode(s)
	return len(s), nil
}
func (z *zapisujacyKodek) Encode(s string) ([]uint, []string, error) {
	if len(s) > z.najwiekszy {
		z.najwiekszy = len(s)
	}
	z.razem += len(s)
	return make([]uint, len(s)), nil, nil
}
func (z *zapisujacyKodek) Decode([]uint) (string, error) { return "", nil }

// Kodowanie jednego długiego członu bez białych znaków rosło z kwadratem
// długości (80 KB: kilka sekund, megabajt: minuty), więc do słownika nie wolno
// podawać więcej niż jeden kawałek o ograniczonym rozmiarze naraz. Sprawdzian
// patrzy na rozmiar kawałków, a nie na zegar, więc nie zależy od szybkości
// maszyny ani od detektora wyścigów.
func TestPoliczNieOddajeSlownikowiDlugichKawalkow(t *testing.T) {
	przypadki := map[string]string{
		"jeden człon":       strings.Repeat("a", 1<<20),
		"base64 bez spacji": strings.Repeat("QUJDREVGR0hJSktMTU5PUFFSU1RVVldYWVo", 30000),
		"same spacje":       strings.Repeat(" ", 1<<20),
		"zwykły tekst":      strings.Repeat("Ala ma kota, a kot ma Alę.\n", 40000),
		"bajty niepoprawne": strings.Repeat("\x80", 1<<18),
	}
	for nazwa, tekst := range przypadki {
		kodek := &zapisujacyKodek{}
		licznik := Licznik{nazwa: "proba", kodowanie: kodek}
		if liczba := licznik.Policz(tekst); liczba != len(tekst) {
			t.Errorf("%s: policzono %d żetonów dla %d bajtów (kawałki zgubiły albo powtórzyły bajty)", nazwa, liczba, len(tekst))
		}
		if kodek.razem != len(tekst) {
			t.Errorf("%s: słownik dostał łącznie %d bajtów z %d", nazwa, kodek.razem, len(tekst))
		}
		if kodek.najwiekszy > granicaKawalka {
			t.Errorf("%s: słownik dostał kawałek %d bajtów, granica %d", nazwa, kodek.najwiekszy, granicaKawalka)
		}
	}
}

// Cięcie na kawałki nie zmienia liczby żetonów zwykłego tekstu: tnie się tylko
// po nowym wierszu albo przed spacją, czyli na granicy członu.
func TestPoliczKawalkamiZgadzaSieZLiczeniemCalosci(t *testing.T) {
	licznik, err := DlaModelu("gpt-4o")
	if err != nil {
		t.Skipf("brak słownika: %v", err)
	}
	proza := strings.Repeat("Zażółć gęślą jaźń, a potem wróć do domu. Ala ma kota.\nDrugi wiersz bywa dłuższy niż pierwszy, i tak dalej. ", 400)
	pelne, _, err := licznik.kodowanie.Encode(proza)
	if err != nil {
		t.Fatal(err)
	}
	if got := licznik.Policz(proza); got != len(pelne) {
		t.Errorf("kawałkami %d, w całości %d", got, len(pelne))
	}
}

func TestOdetnijKawalekZawszePosuwaSieNaprzod(t *testing.T) {
	// Same bajty kontynuacji UTF-8 nie mają początku znaku, a pętla nie może stanąć.
	tekst := strings.Repeat("\x80", 3*granicaKawalka)
	zlozone := 0
	for len(tekst) > 0 {
		kawalek, reszta := odetnijKawalek(tekst, granicaKawalka)
		if kawalek == "" || len(reszta) >= len(tekst) {
			t.Fatalf("brak postępu: kawałek %d bajtów, reszta %d z %d", len(kawalek), len(reszta), len(tekst))
		}
		zlozone += len(kawalek)
		tekst = reszta
	}
	if zlozone != 3*granicaKawalka {
		t.Errorf("złożone kawałki mają %d bajtów", zlozone)
	}
}
