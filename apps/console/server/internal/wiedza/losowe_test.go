package wiedza

import (
	"math/rand"
	"strings"
	"testing"
	"time"
)

// Losowe teksty z kawałków, które łamią granice (ogonki, bajty niepoprawne,
// końce zdań, puste wiersze): podział ma się zawsze skończyć i dać fragmenty
// niepuste.
func TestPodzielLosoweTekstyKoncza(t *testing.T) {
	kawalki := []string{"a", "słowo", " ", "  ", "\n", "\n\n", "\r\n", ".", "!", "?", "ą", "ż", "\x80", "\xff", "😀", "x", "Zdanie bez końca", "..."}
	generator := rand.New(rand.NewSource(7))
	granica := time.Now().Add(15 * time.Second)
	for krok := 0; time.Now().Before(granica) && krok < 4000; krok++ {
		var tresc strings.Builder
		for i, n := 0, generator.Intn(1500); i < n; i++ {
			tresc.WriteString(kawalki[generator.Intn(len(kawalki))])
		}
		dlugosc := []int{-1, 0, 150, 200, 201, 300, 700, 1099, 1100, 1101, 100000}[generator.Intn(11)]
		wynik := make(chan []Fragment, 1)
		tekst := tresc.String()
		go func() { wynik <- Podziel(tekst, dlugosc) }()
		select {
		case fragmenty := <-wynik:
			for i, fragment := range fragmenty {
				if strings.TrimSpace(fragment.Tresc) == "" {
					t.Fatalf("krok %d: fragment %d pusty (długość %d, tekst %q)", krok, i, dlugosc, tekst)
				}
			}
		case <-time.After(3 * time.Second):
			t.Fatalf("krok %d: Podziel zawiesił się (długość %d, tekst %q)", krok, dlugosc, tekst)
		}
	}
}
