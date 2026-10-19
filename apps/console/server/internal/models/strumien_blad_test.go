package models

import "testing"

func TestBladZeZdarzeniaRozpoznajeBladWStrumieniu(t *testing.T) {
	przypadki := []struct {
		nazwa, zdarzenie, komunikat string
		blad                        bool
	}{
		{"obiekt z komunikatem", `{"error":{"message":"przeciążenie","type":"overloaded"}}`, "przeciążenie", true},
		{"błąd tekstowy", `{"error":"limit"}`, `"limit"`, true},
		{"null nie jest błędem", `{"error":null,"choices":[]}`, "", false},
		{"zwykłe zdarzenie", `{"choices":[{"delta":{"content":"a"}}]}`, "", false},
		{"nie obiekt", `[1,2]`, "", false},
	}
	for _, p := range przypadki {
		komunikat, blad := bladZeZdarzenia([]byte(p.zdarzenie))
		if blad != p.blad || komunikat != p.komunikat {
			t.Errorf("%s: jest (%q, %v), oczekiwano (%q, %v)", p.nazwa, komunikat, blad, p.komunikat, p.blad)
		}
	}
}
