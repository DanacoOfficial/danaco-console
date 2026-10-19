package dane

import (
	"context"
	"fmt"
	"sync"
	"testing"
)

// Rdzeń składa kilka magazynów poświadczeń nad jednym plikiem (konta, rozszerzenia, aplikacje),
// więc zamek pojedynczej instancji nie chroni odczytu-zmiany-zapisu: zapis jednej
// zgubiłby wpis drugiej, a wspólna nazwa pliku tymczasowego kończyła się błędem.
func TestMagazynPoswiadczenPlikowy_WieleInstancjiNadJednymPlikiemNieGubiWpisow(t *testing.T) {
	katalog := t.TempDir()
	const instancji, wpisowNaInstancje = 4, 15
	magazyny := make([]*MagazynPoswiadczenPlikowy, instancji)
	for i := range magazyny {
		magazyny[i] = NowyMagazynPoswiadczenPlikowy(katalog)
	}
	var grupa sync.WaitGroup
	bledy := make(chan error, instancji*wpisowNaInstancje)
	for i, magazyn := range magazyny {
		grupa.Add(1)
		go func() {
			defer grupa.Done()
			for j := 0; j < wpisowNaInstancje; j++ {
				byt := fmt.Sprintf("byt-%d-%d", i, j)
				if _, err := magazyn.Zapisz(context.Background(), byt, "sekret-"+byt); err != nil {
					bledy <- fmt.Errorf("zapis %s: %w", byt, err)
				}
			}
		}()
	}
	grupa.Wait()
	close(bledy)
	for err := range bledy {
		t.Error(err)
	}
	czytelnik := NowyMagazynPoswiadczenPlikowy(katalog)
	for i := 0; i < instancji; i++ {
		for j := 0; j < wpisowNaInstancje; j++ {
			byt := fmt.Sprintf("byt-%d-%d", i, j)
			if wartosc, jest := czytelnik.Odczytaj(context.Background(), byt); !jest || wartosc != "sekret-"+byt {
				t.Errorf("wpis %s zgubiony albo zmieniony: %q, %v", byt, wartosc, jest)
			}
		}
	}
}
