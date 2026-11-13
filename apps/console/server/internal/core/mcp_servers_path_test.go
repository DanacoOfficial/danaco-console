package core

import "testing"

// Ścieżka skryptu serwera MCP i konto domyślne odpowiadają układowi /danaco-* po migracji katalogów
// (07.10.2026), a zmienna DANACO_MCP_SERVER_SCRIPT zastępuje ścieżkę bez przebudowy rdzenia.
func TestSciezkaSerweraMcpUkladuDanacoIWskazanieZeZmiennej(t *testing.T) {
	t.Setenv(zmiennaSkryptuSerweraMcp, "")
	if got := SciezkaUruchomieniaSerweraMcp(); got != sciezkaUruchomieniaSerweraMcp {
		t.Fatalf("ścieżka domyślna = %q, oczekiwano %q", got, sciezkaUruchomieniaSerweraMcp)
	}
	if UzytkownikSerweraMcpDomyslny != "danaco-official" {
		t.Fatalf("konto domyślne mostu = %q, oczekiwano danaco-official", UzytkownikSerweraMcpDomyslny)
	}
	t.Setenv(zmiennaSkryptuSerweraMcp, "/inna/sciezka/uruchom-stdio.sh")
	argumenty := argumentyPolaczenia(AdresPolaczeniaSerweraMcp{Uzytkownik: "danaco-official", Host: "h", Port: "22"}, "zapis")
	if ostatni := argumenty[len(argumenty)-1]; ostatni != "/inna/sciezka/uruchom-stdio.sh zapis" {
		t.Fatalf("polecenie mostu = %q", ostatni)
	}
	if konto := argumenty[len(argumenty)-2]; konto != "danaco-official@h" {
		t.Fatalf("adres mostu = %q", konto)
	}
}
