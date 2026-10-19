package transport

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"

	"danacoconsole/server/internal/protocol"
	"danacoconsole/shared"
)

// rdzenPoPowitaniu wiąże gniazdo z kontem w powitaniu, tak jak robi to rdzeń
// przy ważnym tokenie sesji bramki.
type rdzenPoPowitaniu struct {
	zamek     sync.Mutex
	zwiazane  map[string]bool
	wykonanie []shared.MessageType
}

func (r *rdzenPoPowitaniu) Obsluz(_ context.Context, z protocol.Request, u Ujscie) protocol.Koperta {
	r.zamek.Lock()
	r.wykonanie = append(r.wykonanie, z.Komenda)
	if z.Komenda == shared.CommandConnectionHello {
		r.zwiazane[u.Id()] = true
		u.PrzypiszKonto("42")
	}
	r.zamek.Unlock()
	return protocol.KopertaOdpowiedzi(z.Koperta(), protocol.Odpowiedz{Status: shared.EnvelopeStatusOk})
}

func (r *rdzenPoPowitaniu) PolaczenieZwiazane(id string) bool {
	r.zamek.Lock()
	defer r.zamek.Unlock()
	return r.zwiazane[id]
}

// Przy wymogu logowania gniazdo przed bramką czyta ramki do 64 KiB. Gdy powitanie
// z ważnym tokenem przypisze mu konto, pierwsza komenda ponad ten limit (na
// przykład wiadomość z wklejonym logiem) nie może zrywać połączenia kodem 1009.
func TestPoPowitaniuZTokenemGniazdoPrzyjmujeDuzaRamke(t *testing.T) {
	rdzen := &rdzenPoPowitaniu{zwiazane: map[string]bool{}}
	ustawienia := Domyslne()
	ustawienia.Adres = "127.0.0.1"
	ustawienia.PortDowolny = true
	ustawienia.Dziennik = log.New(io.Discard, "", 0)
	wymog := true
	ustawienia.WymogLogowania = &wymog
	serwer := Nowy(ustawienia)
	serwer.PodlaczRdzen(rdzen)
	zycie, zakoncz := context.WithCancel(context.Background())
	t.Cleanup(zakoncz)
	if err := serwer.Uruchom(zycie); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = serwer.Zamknij() })

	ctx, przerwij := context.WithTimeout(context.Background(), 10*time.Second)
	defer przerwij()
	gniazdo, _, err := websocket.Dial(ctx, "ws://"+serwer.Adres()+SciezkaGniazdaDomyslna, &websocket.DialOptions{
		HTTPHeader: http.Header{"Origin": []string{"http://localhost"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer gniazdo.CloseNow()
	gniazdo.SetReadLimit(1 << 20)

	wyslij := func(komenda shared.MessageType, id string, ladunek any) protocol.Koperta {
		t.Helper()
		koperta, err := protocol.NowaKoperta(komenda, id, "", ladunek)
		if err != nil {
			t.Fatal(err)
		}
		bajty, _ := protocol.Zakoduj(koperta)
		if err := gniazdo.Write(ctx, websocket.MessageText, bajty); err != nil {
			t.Fatalf("zapis %s: %v", komenda, err)
		}
		_, dane, err := gniazdo.Read(ctx)
		if err != nil {
			t.Fatalf("odpowiedź na %s: %v (kod zamknięcia %d)", komenda, err, websocket.CloseStatus(err))
		}
		var odpowiedz protocol.Koperta
		if err := json.Unmarshal(dane, &odpowiedz); err != nil {
			t.Fatal(err)
		}
		return odpowiedz
	}

	if odpowiedz := wyslij(shared.CommandConnectionHello, "h1", map[string]string{"clientId": "k"}); odpowiedz.Id != "h1" {
		t.Fatalf("odpowiedź na powitanie: %+v", odpowiedz)
	}
	duza := map[string]string{"pad": strings.Repeat("x", 4*LimitOdczytuPrzedBramka)}
	odpowiedz := wyslij(shared.CommandConfigGet, "c1", duza)
	if odpowiedz.Id != "c1" || odpowiedz.Status == nil || *odpowiedz.Status != shared.EnvelopeStatusOk {
		t.Fatalf("odpowiedź na dużą komendę po powitaniu: %+v", odpowiedz)
	}
}
