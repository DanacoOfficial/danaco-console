package podagenci

import (
	"testing"

	"danacoconsole/server/internal/dane"
)

func czynnych(n int) []dane.Podagent {
	wiersze := make([]dane.Podagent, 0, n)
	for i := 0; i < n; i++ {
		wiersze = append(wiersze, dane.Podagent{Stan: dane.StanPodagentaOczekuje})
	}
	return wiersze
}

func TestMiejscaWSieciPrzycinaDoWolnych(t *testing.T) {
	trzy, dziesiec := 3, 10
	przypadki := []struct {
		nazwa     string
		zastani   []dane.Podagent
		zadane    *int
		ile       int
		pelna     bool
		oPowodzie bool
	}{
		{"pusta sieć, brak wskazania", nil, nil, 1, false, false},
		{"mieści się", czynnych(5), &trzy, 3, false, false},
		{"przycina do wolnych", czynnych(10), &dziesiec, 5, false, true},
		{"pełna", czynnych(GranicaSieci), &trzy, 0, true, true},
		{"zakończeni nie zajmują miejsc", append(czynnych(2), dane.Podagent{Stan: dane.StanPodagentaUkonczony}), &trzy, 3, false, false},
	}
	for _, p := range przypadki {
		przydzial := MiejscaWSieci(p.zastani, p.zadane)
		if przydzial.Ile != p.ile || przydzial.Pelna() != p.pelna || (przydzial.Powod != "") != p.oPowodzie {
			t.Errorf("%s: %+v, oczekiwano Ile=%d pelna=%v powod=%v", p.nazwa, przydzial, p.ile, p.pelna, p.oPowodzie)
		}
	}
}

func TestBramkaZwolnienieJestIdempotentne(t *testing.T) {
	b := NowaBramkaRozruchu()
	zwolnij, ok := b.Wpusc(t.Context())
	if !ok {
		t.Fatal("bramka nie wpuściła pierwszego")
	}
	zwolnij()
	zwolnij()
	if b.Zajete() != 0 {
		t.Errorf("po podwójnym zwolnieniu zajęte = %d, oczekiwano 0", b.Zajete())
	}
}
