package konfig

import "testing"

// Usun zdejmuje zapis spod danego poziomu, zasięgu i klucza niezależnie od
// osi, pod którą go zapisano (B-18); cudzy zasięg zostaje.
func TestZrodloPamieciowe_UsunZdejmujeWpisyWszystkichOsi(t *testing.T) {
	zrodlo := NoweZrodloPamieciowe()
	rodzaj := RodzajLubTekst("")
	zrodlo.ustawWOsi(Adres{Poziom: PoziomAplikacji, KluczZasiegu: "a", Os: OsPlatformy}, "k", "1", rodzaj)
	zrodlo.ustawWOsi(Adres{Poziom: PoziomAplikacji, KluczZasiegu: "a", Os: OsModelu, KluczOsi: "model-x"}, "k", "2", rodzaj)
	zrodlo.ustawWOsi(Adres{Poziom: PoziomAplikacji, KluczZasiegu: "b", Os: OsPlatformy}, "k", "3", rodzaj)

	zrodlo.Usun(PoziomAplikacji, "a", "k")

	if ile := len(zrodlo.wpisy); ile != 1 {
		t.Fatalf("po usunięciu zostało %d wpisów, oczekiwano 1 (cudzy zasięg)", ile)
	}
	for _, wpis := range zrodlo.wpisy {
		if wpis.KluczZasiegu != "b" {
			t.Errorf("został wpis zasięgu %q", wpis.KluczZasiegu)
		}
	}
}
