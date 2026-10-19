package wiedza

import (
	"strings"
	"testing"
	"time"
)

func TestPodzielNieZawieszaSie(t *testing.T) {
	przypadki := map[string]string{
		"ą bez spacji":      strings.Repeat("ą", 5000),
		"x bez spacji":      strings.Repeat("x", 5000),
		"bajty niepoprawne": "\xff\xfe\x80" + strings.Repeat("x", 5000),
		"same kontynuacje":  strings.Repeat("\x80", 5000),
		"kropki":            strings.Repeat(".", 5000),
		"nowe wiersze":      strings.Repeat("\n", 5000),
		"zdania bez spacji": strings.Repeat("a.", 3000),
		"emoji":             strings.Repeat("😀", 3000),
		"spacje":            strings.Repeat(" ", 5000),
		"długie z wiersze":  strings.Repeat(strings.Repeat("x", 400)+"\n", 20),
	}
	for nazwa, tresc := range przypadki {
		for _, dlugosc := range []int{0, 1, 199, 200, 201, 700, 1100, 5000, -5} {
			zrobione := make(chan struct{})
			go func() {
				defer close(zrobione)
				Podziel(tresc, dlugosc)
			}()
			select {
			case <-zrobione:
			case <-time.After(5 * time.Second):
				t.Fatalf("Podziel zawiesił się: %s, długość %d", nazwa, dlugosc)
			}
		}
	}
}
