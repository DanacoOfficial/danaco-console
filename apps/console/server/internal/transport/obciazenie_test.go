package transport

import (
	"context"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"

	"danacoconsole/server/internal/protocol"
	"danacoconsole/shared"
)

// Rozgłaszanie, nawiązywanie i zrywanie gniazd idą równolegle, a zatrzymanie
// serwera w trakcie nie może zawiesić się ani wywołać wyścigu (go test -race).
func TestRozglaszanieZRownoleglymiPolaczeniamiIZatrzymaniem(t *testing.T) {
	serwer, adres := podnies(t, &rdzenAtrapa{})

	var rozeslano atomic.Int64
	zatrzymaj := make(chan struct{})
	var rozglaszajacy sync.WaitGroup
	rozglaszajacy.Add(1)
	go func() {
		defer rozglaszajacy.Done()
		koperta := protocol.Koperta{Type: shared.EventConnectionUnknown, Timestamp: protocol.Teraz()}
		for {
			select {
			case <-zatrzymaj:
				return
			default:
				rozeslano.Add(int64(serwer.Rozglos("", koperta)))
			}
		}
	}()

	var klienci sync.WaitGroup
	for i := 0; i < 24; i++ {
		klienci.Add(1)
		go func(numer int) {
			defer klienci.Done()
			for krok := 0; krok < 5; krok++ {
				ctx, przerwij := context.WithTimeout(context.Background(), 5*time.Second)
				gniazdo, _, err := websocket.Dial(ctx, adres, &websocket.DialOptions{
					HTTPHeader: http.Header{"Origin": []string{"http://localhost"}},
				})
				if err != nil {
					przerwij()
					continue
				}
				bajty, _ := protocol.Zakoduj(protocol.Koperta{
					Type: shared.CommandConnectionHello, Id: "h", Timestamp: protocol.Teraz(),
				})
				_ = gniazdo.Write(ctx, websocket.MessageText, bajty)
				if numer%2 == 0 {
					_, _, _ = gniazdo.Read(ctx)
					_ = gniazdo.Close(websocket.StatusNormalClosure, "")
				} else {
					_ = gniazdo.CloseNow()
				}
				przerwij()
			}
		}(i)
	}

	// Zatrzymanie serwera w trakcie pracy klientów.
	time.Sleep(150 * time.Millisecond)
	zamkniecie := make(chan error, 1)
	go func() { zamkniecie <- serwer.Zamknij() }()
	select {
	case <-zamkniecie:
	case <-time.After(20 * time.Second):
		t.Fatal("Zamknij wisi przy równoległych połączeniach")
	}

	close(zatrzymaj)
	rozglaszajacy.Wait()
	klienci.Wait()
	if liczba := serwer.polaczenia.liczba(); liczba != 0 {
		// Wykreślenie z rejestru idzie z gorutyn obsługi; poczekaj na ich koniec.
		czas := time.Now().Add(5 * time.Second)
		for serwer.polaczenia.liczba() != 0 && time.Now().Before(czas) {
			time.Sleep(10 * time.Millisecond)
		}
		if liczba = serwer.polaczenia.liczba(); liczba != 0 {
			t.Fatalf("po zatrzymaniu w rejestrze zostało %d połączeń", liczba)
		}
	}
}
