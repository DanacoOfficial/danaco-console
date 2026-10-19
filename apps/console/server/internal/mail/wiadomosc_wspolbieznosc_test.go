package mail

import (
	"sync"
	"testing"
)

// Komplet szablonów jest wczytywany raz i dzielony przez wszystkie żądania
// (core.kompletListow); równoległe Build nie może dawać wyścigu ani
// mieszać wartości jednej wiadomości z drugą (uruchamiać z -race).
func TestBuildRownolegleNaWspolnymKomplecie(t *testing.T) {
	set := wczytaj(t)
	kinds := Kinds()
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < 20; i++ {
				kind := kinds[(g+i)%len(kinds)]
				msg, err := set.Build(kind, koperta(), wartosci(t, set, kind), znaki())
				if err != nil {
					t.Errorf("%s: %v", kind, err)
					return
				}
				if len(msg.Data) == 0 || msg.MessageID == "" {
					t.Errorf("%s: pusta wiadomość", kind)
				}
			}
		}(g)
	}
	wg.Wait()
}
