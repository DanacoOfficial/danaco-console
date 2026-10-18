package konfiguracja

import "testing"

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
	kon, err = zastosuj(t, map[string]string{"DANACO_NADAWCA_PORT": "465"})
	if err != nil || kon.NadawcaPort != 465 {
		t.Fatalf("port z aliasu: %d, %v", kon.NadawcaPort, err)
	}
	kon, err = zastosuj(t, map[string]string{"DANACO_SENDER_PORT": "25", "DANACO_NADAWCA_PORT": "465"})
	if err != nil || kon.NadawcaPort != 25 {
		t.Fatalf("nazwa udokumentowana ma pierwszeństwo: %d, %v", kon.NadawcaPort, err)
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
