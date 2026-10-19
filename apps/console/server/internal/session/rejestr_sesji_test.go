package session

import (
	"sync"
	"testing"
)

// SesjeKonta czyta rejestr pod zamkiem: rownolegly zapis nie moze dac wyscigu
// (uruchamiac z -race) ani pomieszac kont.
func TestSesjeKontaRownolegleZZapisem(t *testing.T) {
	r := NowyRejestr()
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 200; i++ {
			r.ZalozSesje("zapis", "", int64(i%2+1))
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 200; i++ {
			for _, s := range r.SesjeKonta(1) {
				if s.KontoId != 1 {
					t.Errorf("sesja konta %d w wykazie konta 1", s.KontoId)
				}
			}
		}
	}()
	wg.Wait()
	if n := len(r.SesjeKonta(1)); n != 100 {
		t.Errorf("konto 1 ma %d sesji, oczekiwano 100", n)
	}
	if n := len(r.SesjeKonta(99)); n != 0 {
		t.Errorf("konto 99 ma %d sesji, oczekiwano 0", n)
	}
}
