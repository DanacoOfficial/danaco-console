// Odpowiedzialność pliku: odczyt z granicą dla wpisów archiwów ZIP i strumieni
// PDF, które pochodzą od obcych dokumentów. Wpis o ogromnym współczynniku
// kompresji nie może rozpakować się w całości do pamięci.
package core

import (
	"fmt"
	"io"
	"log"
	"runtime/debug"
	"sync"
)

// czytajZLimitem czyta strumień do końca, ale nie więcej niż granicaSkladnikaArchiwum
// bajtów; nadmiar jest błędem, a nie cichym ucięciem treści.
func czytajZLimitem(strumien io.Reader) ([]byte, error) {
	bajty, err := io.ReadAll(io.LimitReader(strumien, granicaSkladnikaArchiwum+1))
	if err != nil {
		return nil, err
	}
	if len(bajty) > granicaSkladnikaArchiwum {
		return nil, fmt.Errorf("składnik dokumentu po rozpakowaniu przekracza granicę %d MiB",
			granicaSkladnikaArchiwum>>20)
	}
	return bajty, nil
}

// odzyskajPanikeTla łapie panikę w goroutinie pracy w tle, bo panika bez
// recover zabiłaby cały proces rdzenia. Wołać jako `defer` na początku
// goroutiny.
func odzyskajPanikeTla(opis string) {
	if powod := recover(); powod != nil {
		log.Printf("moduł rdzenia: panika w pracy w tle (%s): %v\n%s", opis, powod, debug.Stack())
	}
}

// bezPaniki wykonuje jeden obrót pętli pracy w tle tak, żeby panika w nim nie zabiła procesu rdzenia
// ani samej pętli: następny obrót rusza normalnie.
func bezPaniki(opis string, praca func()) {
	defer odzyskajPanikeTla(opis)
	praca()
}

// zalogujBladTrwalosci odnotowuje błąd zapisu stanu, którego wołający nie może
// naprawić na miejscu (praca w tle, domknięcie procesu): stan w bazie bywa wtedy
// nieaktualny i Operator ma mieć ślad w dzienniku zamiast ciszy.
func zalogujBladTrwalosci(opis string, err error) {
	if err != nil {
		log.Printf("moduł rdzenia: zapis stanu nie powiódł się (%s): %v", opis, err)
	}
}

// buforOgraniczony zbiera wyjście procesu do zadanej granicy; resztę
// odrzuca, nie przerywając procesu błędem zapisu.
type buforOgraniczony struct {
	zamek   sync.Mutex
	bajty   []byte
	granica int
}

func (b *buforOgraniczony) Write(dane []byte) (int, error) {
	b.zamek.Lock()
	defer b.zamek.Unlock()
	if wolne := b.granica - len(b.bajty); wolne > 0 {
		if len(dane) < wolne {
			wolne = len(dane)
		}
		b.bajty = append(b.bajty, dane[:wolne]...)
	}
	return len(dane), nil
}
