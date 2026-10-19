package zewnetrzne

import (
	"testing"
	"time"
)

// Żądanie od serwera programów (na przykład ping) niesie id z jego własnej
// numeracji. Nie wolno go brać za odpowiedź na zlecenie o tym samym numerze.
func TestRozdajPomijaZadaniaSerwera(t *testing.T) {
	p := &polaczenieMcp{oczekujace: map[int64]chan odpowiedzMcp{}}
	kanal := make(chan odpowiedzMcp, 1)
	p.oczekujace[1] = kanal

	p.rozdaj([]byte(`{"jsonrpc":"2.0","id":1,"method":"ping"}`))
	select {
	case o := <-kanal:
		t.Fatalf("żądanie serwera rozstrzygnęło zlecenie: %+v", o)
	case <-time.After(50 * time.Millisecond):
	}
	if _, jest := p.oczekujace[1]; !jest {
		t.Fatal("zlecenie zniknęło z oczekujących po żądaniu serwera")
	}

	p.rozdaj([]byte(`{"jsonrpc":"2.0","id":1,"result":{"ok":true}}`))
	select {
	case o := <-kanal:
		if o.blad != nil || string(o.wynik) != `{"ok":true}` {
			t.Fatalf("odpowiedź: %+v", o)
		}
	case <-time.After(time.Second):
		t.Fatal("odpowiedź nie dotarła")
	}
}
