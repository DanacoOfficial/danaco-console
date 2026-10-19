package core

import "testing"

func TestCzystyAdresPocztowy(t *testing.T) {
	dobre := map[string]string{
		"ala@przyklad.pl":       "ala@przyklad.pl",
		"<ala@przyklad.pl>":     "ala@przyklad.pl",
		"Ala.K+tag@Przyklad.pl": "Ala.K+tag@Przyklad.pl",
	}
	for wejscie, oczekiwany := range dobre {
		if wynik, ok := czystyAdresPocztowy(wejscie); !ok || wynik != oczekiwany {
			t.Errorf("%q: %q %v", wejscie, wynik, ok)
		}
	}
	for _, zle := range []string{
		`"<b>x</b>" <a@b.pl>`, "Jan <a@b.pl>", "bez-malpy", "a@b.pl\r\nBcc: x@y.pl", "",
	} {
		if wynik, ok := czystyAdresPocztowy(zle); ok {
			t.Errorf("%q powinien być odrzucony, dał %q", zle, wynik)
		}
	}
}
