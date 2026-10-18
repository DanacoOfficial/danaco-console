package zewnetrzne

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"
	"time"
)

// uchwytAtrapy oddaje wyjście z potoku zapisywanego powoli, a Czekaj kończy się od razu — gdyby zbierz wołał Czekaj przed końcem odczytu, wynik byłby ucięty (C-09).
type uchwytAtrapy struct {
	wyjscie      io.Reader
	bladCzytania error
}

func (u *uchwytAtrapy) Pid() int                { return 0 }
func (u *uchwytAtrapy) Wejscie() io.WriteCloser { return nil }
func (u *uchwytAtrapy) Wyjscie() io.Reader      { return u.wyjscie }
func (u *uchwytAtrapy) Diagnostyka() io.Reader  { return bytes.NewReader(nil) }
func (u *uchwytAtrapy) Czekaj() error           { return nil }
func (u *uchwytAtrapy) Ubij() error             { return nil }

type czytnikZBledem struct{ dane []byte }

func (c *czytnikZBledem) Read(p []byte) (int, error) {
	if len(c.dane) == 0 {
		return 0, errors.New("potok pękł")
	}
	n := copy(p, c.dane)
	c.dane = c.dane[n:]
	return n, nil
}

func TestZbierzCzytaWyjscieDoKonca(t *testing.T) {
	pelne := bytes.Repeat([]byte("x"), 1<<20)
	czytnik, pisarz := io.Pipe()
	go func() {
		for i := 0; i < len(pelne); i += 4096 {
			_, _ = pisarz.Write(pelne[i : i+4096])
			time.Sleep(10 * time.Microsecond)
		}
		_ = pisarz.Close()
	}()
	wynik, err := zbierz(context.Background(), Narzedzie{Nazwa: "test"}, &uchwytAtrapy{wyjscie: czytnik}, nil, 10*time.Second)
	if err != nil {
		t.Fatalf("zbierz: %v", err)
	}
	if len(wynik.Wyjscie) != len(pelne) {
		t.Fatalf("wyjście ucięte: %d z %d bajtów", len(wynik.Wyjscie), len(pelne))
	}
}

func TestZbierzZglaszaBladOdczytu(t *testing.T) {
	_, err := zbierz(context.Background(), Narzedzie{Nazwa: "test"},
		&uchwytAtrapy{wyjscie: &czytnikZBledem{dane: []byte("abc")}}, nil, 10*time.Second)
	if err == nil {
		t.Fatal("błąd odczytu wyjścia został połknięty")
	}
}
