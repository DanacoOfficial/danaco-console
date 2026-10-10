// Migracja 500: katalogi wag wskazują katalog modeli na serwerze programów, a zapisy wskazujące usunięte
// środowiska pythonowe znikają razem z wartościami domyślnymi, które do nich prowadziły.
package store_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMigracjaProgramowNaNexusieCzysciWskazaniaNaUsunieteSrodowiska(t *testing.T) {
	baza := swiezaBazaWiedzy(t)
	const stare = "/danaco-server/danaco-projects/danaco-console/environments/production/app/srodowiska/wiedza/bin/python"

	if _, err := baza.DB.Exec(`UPDATE definicja_ustawienia SET wartosc_domyslna = ? WHERE klucz = 'wiedza_program'`, stare); err != nil {
		t.Fatal(err)
	}
	if _, err := baza.DB.Exec(`INSERT INTO ustawienie (poziom_zasiegu_id, klucz, wartosc)
		SELECT id, 'wiedza_program', ? FROM poziom_zasiegu LIMIT 1`, stare); err != nil {
		t.Fatalf("nie można założyć zapisu Operatora: %v", err)
	}
	if _, err := baza.DB.Exec(`INSERT INTO ustawienie (poziom_zasiegu_id, klucz, wartosc)
		SELECT id, 'mowa_program', '/usr/bin/python3' FROM poziom_zasiegu LIMIT 1`); err != nil {
		t.Fatalf("nie można założyć zapisu Operatora: %v", err)
	}

	tresc, err := os.ReadFile(filepath.Join("migracja_500_programy_na_serwerze_programow.sql"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := baza.DB.Exec(string(tresc)); err != nil {
		t.Fatalf("migracja 500 powtórzona na bazie ze starymi wskazaniami: %v", err)
	}

	var domyslna string
	if err := baza.DB.QueryRow(`SELECT wartosc_domyslna FROM definicja_ustawienia WHERE klucz = 'wiedza_program'`).Scan(&domyslna); err != nil {
		t.Fatal(err)
	}
	if domyslna != "" {
		t.Errorf("wartość domyślna wskazująca usunięte środowisko powinna wrócić do pustej, jest %q", domyslna)
	}
	var zapisy int
	if err := baza.DB.QueryRow(`SELECT COUNT(*) FROM ustawienie WHERE klucz = 'wiedza_program'`).Scan(&zapisy); err != nil {
		t.Fatal(err)
	}
	if zapisy != 0 {
		t.Errorf("zapis wskazujący usunięte środowisko powinien zniknąć, zostało %d", zapisy)
	}
	var zachowane string
	if err := baza.DB.QueryRow(`SELECT wartosc FROM ustawienie WHERE klucz = 'mowa_program'`).Scan(&zachowane); err != nil {
		t.Fatalf("zapis Operatora spoza środowisk został usunięty: %v", err)
	}
	if zachowane != "/usr/bin/python3" {
		t.Errorf("zapis Operatora zmieniony na %q", zachowane)
	}
}

func TestKatalogiWagWskazujaKatalogModeliNaSerwerzeProgramow(t *testing.T) {
	baza := swiezaBazaWiedzy(t)
	for _, klucz := range []string{"wiedza_katalog_modeli", "wiedza_katalog_przesiewu", "wiedza_katalog_obrazu", "mowa_katalog_modeli"} {
		var domyslna, podpowiedz string
		if err := baza.DB.QueryRow(`SELECT wartosc_domyslna, podpowiedz FROM definicja_ustawienia WHERE klucz = ?`,
			klucz).Scan(&domyslna, &podpowiedz); err != nil {
			t.Fatalf("nastawa %s: %v", klucz, err)
		}
		if !strings.HasPrefix(domyslna, "/danaco-nexus/danaco-programs/modele/") || podpowiedz != domyslna {
			t.Errorf("nastawa %s: wartość %q, podpowiedź %q", klucz, domyslna, podpowiedz)
		}
	}
}
