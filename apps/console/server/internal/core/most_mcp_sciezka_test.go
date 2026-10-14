package core

import "testing"

// Ścieżka skryptu mostu i konto domyślne odpowiadają układowi /danaco-* po przeprowadzce
// (07.10.2026), a zmienna DANACO_MOST_SKRYPT zastępuje ścieżkę bez przebudowy rdzenia.
func TestSciezkaMostuUkladuDanacoIWskazanieZeZmiennej(t *testing.T) {
	t.Setenv(zmiennaSkryptuMostu, "")
	if got := SciezkaUruchomieniaMostu(); got != sciezkaUruchomieniaMostu {
		t.Fatalf("ścieżka domyślna = %q, oczekiwano %q", got, sciezkaUruchomieniaMostu)
	}
	if UzytkownikMostuDomyslny != "admin" {
		t.Fatalf("konto domyślne mostu = %q, oczekiwano admin", UzytkownikMostuDomyslny)
	}
	t.Setenv(zmiennaSkryptuMostu, "/inna/sciezka/uruchom-stdio.sh")
	argumenty := argumentyPolaczenia(AdresPolaczeniaMostu{Uzytkownik: "admin", Host: "h", Port: "22"}, "zapis")
	if ostatni := argumenty[len(argumenty)-1]; ostatni != "/inna/sciezka/uruchom-stdio.sh zapis" {
		t.Fatalf("polecenie mostu = %q", ostatni)
	}
	if konto := argumenty[len(argumenty)-2]; konto != "admin@h" {
		t.Fatalf("adres mostu = %q", konto)
	}
}
