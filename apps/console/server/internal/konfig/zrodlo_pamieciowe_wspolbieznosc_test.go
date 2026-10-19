package konfig

import (
	"sync"
	"testing"
)

// Ustaw, Usun i Wpisy rozmawiają ze wspólną mapą z wielu gorutyn; test ma
// sens pod -race i nie może zakończyć się paniką ("concurrent map ...").
func TestZrodloPamieciowe_RownolegleUstawUsunWpisy(t *testing.T) {
	zrodlo := NoweZrodloPamieciowe()
	adres := Adres{Poziom: PoziomAplikacji, KluczZasiegu: "a", Os: OsPlatformy}
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(3)
		go func() {
			defer wg.Done()
			for i := 0; i < 200; i++ {
				zrodlo.Ustaw(PoziomAplikacji, "a", "k", "v", RodzajLubTekst(""))
			}
		}()
		go func() {
			defer wg.Done()
			for i := 0; i < 200; i++ {
				zrodlo.Usun(PoziomAplikacji, "a", "k")
			}
		}()
		go func() {
			defer wg.Done()
			for i := 0; i < 200; i++ {
				if _, err := zrodlo.Wpisy(0, []Adres{adres}); err != nil {
					t.Errorf("Wpisy: %v", err)
				}
			}
		}()
	}
	wg.Wait()
}
