package tokenizator

import "testing"

func TestDlaModeluWybieraSlownikWgPrzedrostka(t *testing.T) {
	przypadki := map[string]string{
		"gpt-4o-2024-08-06": "o200k_base",
		"gpt-4.1-mini":      "o200k_base",
		"gpt-5":             "o200k_base",
		"o4-mini":           "o200k_base",
		"gpt-4-turbo":       "cl100k_base",
		"claude-sonnet":     "cl100k_base",
	}
	for model, oczekiwany := range przypadki {
		licznik, err := DlaModelu(model)
		if err != nil {
			t.Fatalf("%s: %v", model, err)
		}
		if licznik.Nazwa() != oczekiwany {
			t.Errorf("%s: słownik %q, oczekiwano %q", model, licznik.Nazwa(), oczekiwany)
		}
	}
}

func TestPoliczPustyTekstIPoliczenie(t *testing.T) {
	licznik, err := DlaModelu("gpt-4o")
	if err != nil {
		t.Fatal(err)
	}
	if licznik.Policz("") != 0 {
		t.Error("pusty tekst ma zero żetonów")
	}
	if licznik.Policz("Ala ma kota") <= 0 {
		t.Error("niepusty tekst ma mieć dodatnią liczbę żetonów")
	}
}
