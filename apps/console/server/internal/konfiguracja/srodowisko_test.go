package konfiguracja

import (
	"testing"

	"danacoconsole/server/internal/envvars"
)

func zastosuj(t *testing.T, env map[string]string) (Konfiguracja, error) {
	t.Helper()
	var kon Konfiguracja
	err := zastosujSrodowisko(&kon, func(nazwa string) string { return env[nazwa] })
	return kon, err
}

func TestPortNadawcyZeSrodowiska(t *testing.T) {
	kon, err := zastosuj(t, map[string]string{"DANACO_SENDER_PORT": "587"})
	if err != nil || kon.NadawcaPort != 587 {
		t.Fatalf("port z nazwy udokumentowanej: %d, %v", kon.NadawcaPort, err)
	}
}

// Nazwa dawna DANACO_SENDER_PORT, wdrożona przed zmianą nazw zmiennych, jest
// czytana przez pakiet envvars, a nazwa obowiązująca ma pierwszeństwo.
func TestPortNadawcyZNazwyDawnej(t *testing.T) {
	var kon Konfiguracja
	t.Setenv("DANACO_SENDER_PORT", "465")
	if err := zastosujSrodowisko(&kon, envvars.Getenv); err != nil || kon.NadawcaPort != 465 {
		t.Fatalf("port z nazwy dawnej: %d, %v", kon.NadawcaPort, err)
	}
	t.Setenv("DANACO_SENDER_PORT", "25")
	if err := zastosujSrodowisko(&kon, envvars.Getenv); err != nil || kon.NadawcaPort != 25 {
		t.Fatalf("nazwa obowiązująca ma pierwszeństwo: %d, %v", kon.NadawcaPort, err)
	}
}

// Zgoda na jawny tekst poczty jest domyślnie wyłączona (fail-closed), a zmienna
// przyjmuje zapisy logiczne; zapis nieczytelny zatrzymuje start.
func TestPocztaJawnyTekstZeSrodowiska(t *testing.T) {
	kon, err := zastosuj(t, map[string]string{})
	if err != nil || kon.PocztaJawnyTekst {
		t.Fatalf("bez zmiennej zgoda ma być wyłączona: %v, %v", kon.PocztaJawnyTekst, err)
	}
	for _, wartosc := range []string{"1", "true", "TRUE"} {
		kon, err = zastosuj(t, map[string]string{"DANACO_MAIL_PLAINTEXT": wartosc})
		if err != nil || !kon.PocztaJawnyTekst {
			t.Errorf("wartość %q miała włączyć zgodę: %v, %v", wartosc, kon.PocztaJawnyTekst, err)
		}
	}
	for _, wartosc := range []string{"0", "false"} {
		kon, err = zastosuj(t, map[string]string{"DANACO_MAIL_PLAINTEXT": wartosc})
		if err != nil || kon.PocztaJawnyTekst {
			t.Errorf("wartość %q miała zostawić zgodę wyłączoną: %v, %v", wartosc, kon.PocztaJawnyTekst, err)
		}
	}
	if _, err = zastosuj(t, map[string]string{"DANACO_MAIL_PLAINTEXT": "tak"}); err == nil {
		t.Error("zapis nieczytelny powinien zatrzymać start")
	}
}

func TestPortNadawcyPozaZakresemOdrzucony(t *testing.T) {
	for _, wartosc := range []string{"0", "-1", "70000", "abc"} {
		if _, err := zastosuj(t, map[string]string{"DANACO_SENDER_PORT": wartosc}); err == nil {
			t.Errorf("wartość %q powinna być odrzucona przy starcie", wartosc)
		}
	}
	k := Konfiguracja{Rola: RolaWszystko, Port: 8080, KatalogDanych: "x", NadawcaPort: 70000}
	if err := k.Sprawdz(); err == nil {
		t.Error("Sprawdz powinno odrzucić port nadawcy 70000")
	}
}
