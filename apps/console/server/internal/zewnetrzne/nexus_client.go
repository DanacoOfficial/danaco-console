// Odpowiedzialność pliku: trwały klient serwera MCP po stdio — jeden proces na usługę, wiele wywołań
// naraz, ponowne uruchomienie po śmierci procesu. Klient z pakietu core leży w pakiecie importującym
// ten pakiet i obsługuje jedną komendę naraz, więc tu stoi własny.
package zewnetrzne

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

const (
	wersjaProtokoluMcp   = "2025-06-18"
	czasUzgodnieniaMcp   = 90 * time.Second
	rozmiarOgonaStderr   = 2048
	zmiennaPrzydzialuMcp = "DANACO_ASSIGNMENT"
	zmiennaKatalogMcp    = "DANACO_CATALOG"
)

var errNieWyslano = errors.New("zlecenie nie zostało wysłane")

type odpowiedzMcp struct {
	wynik json.RawMessage
	blad  error
}

type wynikNarzedziaMcp struct {
	Tresc []struct {
		Typ   string `json:"type"`
		Tekst string `json:"text"`
	} `json:"content"`
	Blad bool `json:"isError"`
}

type klientMcp struct {
	ustawienia UstawieniaToru
	mu         sync.Mutex
	pol        *polaczenieMcp
}

type polaczenieMcp struct {
	cmd        *exec.Cmd
	stdin      io.WriteCloser
	zapis      sync.Mutex
	mu         sync.Mutex
	oczekujace map[int64]chan odpowiedzMcp
	nastepny   int64
	koniec     error
	zakonczone chan struct{}
	ogon       *ogonStrumienia
}

type ogonStrumienia struct {
	mu    sync.Mutex
	bajty []byte
}

func (o *ogonStrumienia) Write(p []byte) (int, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.bajty = append(o.bajty, p...)
	if nadmiar := len(o.bajty) - rozmiarOgonaStderr; nadmiar > 0 {
		o.bajty = o.bajty[nadmiar:]
	}
	return len(p), nil
}

func (o *ogonStrumienia) tekst() string {
	o.mu.Lock()
	defer o.mu.Unlock()
	return strings.TrimSpace(string(o.bajty))
}

func nowyKlientMcp(u UstawieniaToru) *klientMcp {
	return &klientMcp{ustawienia: u}
}

func (k *klientMcp) srodowisko() []string {
	var wynik []string
	for _, wpis := range os.Environ() {
		if strings.HasPrefix(wpis, zmiennaPrzydzialuMcp+"=") || strings.HasPrefix(wpis, zmiennaKatalogMcp+"=") {
			continue
		}
		wynik = append(wynik, wpis)
	}
	if k.ustawienia.Przydzial != "" {
		wynik = append(wynik, zmiennaPrzydzialuMcp+"="+k.ustawienia.Przydzial)
	}
	if k.ustawienia.KatalogKopii != "" {
		wynik = append(wynik, zmiennaKatalogMcp+"="+k.ustawienia.KatalogKopii)
	}
	return wynik
}

func (k *klientMcp) polaczenie(ctx context.Context) (*polaczenieMcp, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.pol != nil && !k.pol.martwe() {
		return k.pol, nil
	}
	cmd := exec.Command(k.ustawienia.Interpreter, k.ustawienia.SerwerMCP)
	cmd.Env = k.srodowisko()
	wejscie, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("nie można otworzyć wejścia serwera programów: %w", err)
	}
	wyjscie, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("nie można otworzyć wyjścia serwera programów: %w", err)
	}
	p := &polaczenieMcp{
		cmd: cmd, stdin: wejscie,
		oczekujace: map[int64]chan odpowiedzMcp{},
		zakonczone: make(chan struct{}),
		ogon:       &ogonStrumienia{},
	}
	cmd.Stderr = p.ogon
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("nie można uruchomić serwera programów (%s %s): %w",
			k.ustawienia.Interpreter, k.ustawienia.SerwerMCP, err)
	}
	go p.czytaj(wyjscie)
	if err := p.uzgodnij(ctx); err != nil {
		p.zamknij()
		return nil, err
	}
	k.pol = p
	return p, nil
}

func (k *klientMcp) zamknij() {
	k.mu.Lock()
	p := k.pol
	k.pol = nil
	k.mu.Unlock()
	if p != nil {
		p.zamknij()
	}
}

// Zlecenie, którego nie udało się wysłać, powtarza się raz na świeżym procesie; wysłane nie jest powtarzane,
// bo program mógł już ruszyć.
func (k *klientMcp) wolajNarzedzie(ctx context.Context, narzedzie string, argumenty map[string]any,
	czekanie time.Duration) (string, error) {

	var ostatni error
	for proba := 0; proba < 2; proba++ {
		p, err := k.polaczenie(ctx)
		if err != nil {
			return "", err
		}
		tekst, err := p.wolajNarzedzie(ctx, narzedzie, argumenty, czekanie)
		if errors.Is(err, errNieWyslano) {
			ostatni = err
			continue
		}
		return tekst, err
	}
	return "", ostatni
}

func (p *polaczenieMcp) martwe() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.koniec != nil
}

func (p *polaczenieMcp) zamknij() {
	_ = p.stdin.Close()
	select {
	case <-p.zakonczone:
	case <-time.After(3 * time.Second):
		_ = p.cmd.Process.Kill()
		<-p.zakonczone
	}
}

// granicaWierszaMcp chroni pamięć rdzenia przed serwerem programów piszącym bez końca wiersza (C-25).
const granicaWierszaMcp = 64 << 20

var errWierszaMcpZaDlugi = errors.New("wiersz serwera programów przekroczył dopuszczalny rozmiar")

// czytajWiersz czyta jeden wiersz (z końcowym '\n'); wiersz dłuższy niż granica kończy się błędem.
func czytajWiersz(czytnik *bufio.Reader, granica int) ([]byte, error) {
	var linia []byte
	for {
		kawalek, err := czytnik.ReadSlice('\n')
		linia = append(linia, kawalek...)
		if err == bufio.ErrBufferFull {
			if len(linia) > granica {
				return nil, errWierszaMcpZaDlugi
			}
			continue
		}
		return linia, err
	}
}

func (p *polaczenieMcp) czytaj(zrodlo io.Reader) {
	czytnik := bufio.NewReaderSize(zrodlo, 1<<20)
	var powod error = io.EOF
	for {
		linia, err := czytajWiersz(czytnik, granicaWierszaMcp)
		if strings.TrimSpace(string(linia)) != "" {
			p.rozdaj(linia)
		}
		if err != nil {
			powod = err
			break
		}
	}
	_ = p.cmd.Wait()
	tekst := "serwer programów zakończył pracę (" + powod.Error() + ")"
	if ogon := p.ogon.tekst(); ogon != "" {
		tekst += ": " + ogon
	}
	p.mu.Lock()
	p.koniec = errors.New(tekst)
	for id, kanal := range p.oczekujace {
		kanal <- odpowiedzMcp{blad: p.koniec}
		delete(p.oczekujace, id)
	}
	p.mu.Unlock()
	close(p.zakonczone)
}

func (p *polaczenieMcp) rozdaj(linia []byte) {
	var wiadomosc struct {
		Id     *int64          `json:"id"`
		Metoda string          `json:"method"`
		Wynik  json.RawMessage `json:"result"`
		Blad   *struct {
			Kod       int    `json:"code"`
			Komunikat string `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal(linia, &wiadomosc) != nil || wiadomosc.Id == nil {
		return
	}
	// Żądanie od serwera (ping, roots/list) też niesie id, a jego numeracja jest
	// własna, więc mogłoby zbiec się z numerem naszego zlecenia i rozstrzygnąć je
	// pustym wynikiem. Odpowiedź nie ma pola method.
	if wiadomosc.Metoda != "" {
		return
	}
	p.mu.Lock()
	kanal, jest := p.oczekujace[*wiadomosc.Id]
	delete(p.oczekujace, *wiadomosc.Id)
	p.mu.Unlock()
	if !jest {
		return
	}
	if wiadomosc.Blad != nil {
		kanal <- odpowiedzMcp{blad: fmt.Errorf("serwer programów odrzucił zlecenie (%d): %s",
			wiadomosc.Blad.Kod, wiadomosc.Blad.Komunikat)}
		return
	}
	kanal <- odpowiedzMcp{wynik: wiadomosc.Wynik}
}

func (p *polaczenieMcp) wyslij(ramka any) error {
	bajty, err := json.Marshal(ramka)
	if err != nil {
		return err
	}
	p.zapis.Lock()
	defer p.zapis.Unlock()
	_, err = p.stdin.Write(append(bajty, '\n'))
	return err
}

func (p *polaczenieMcp) zadanie(ctx context.Context, metoda string, parametry any,
	czekanie time.Duration) (json.RawMessage, error) {

	kanal := make(chan odpowiedzMcp, 1)
	p.mu.Lock()
	if p.koniec != nil {
		p.mu.Unlock()
		return nil, fmt.Errorf("%w: %v", errNieWyslano, p.koniec)
	}
	p.nastepny++
	id := p.nastepny
	p.oczekujace[id] = kanal
	p.mu.Unlock()

	ramka := map[string]any{"jsonrpc": "2.0", "id": id, "method": metoda, "params": parametry}
	if err := p.wyslij(ramka); err != nil {
		p.usunOczekujace(id)
		return nil, fmt.Errorf("%w: %v", errNieWyslano, err)
	}
	zegar := time.NewTimer(czekanie)
	defer zegar.Stop()
	select {
	case odpowiedz := <-kanal:
		return odpowiedz.wynik, odpowiedz.blad
	case <-zegar.C:
		p.usunOczekujace(id)
		return nil, fmt.Errorf("serwer programów nie odpowiedział w %s", czekanie)
	case <-ctx.Done():
		p.usunOczekujace(id)
		return nil, ctx.Err()
	}
}

func (p *polaczenieMcp) usunOczekujace(id int64) {
	p.mu.Lock()
	delete(p.oczekujace, id)
	p.mu.Unlock()
}

func (p *polaczenieMcp) uzgodnij(ctx context.Context) error {
	_, err := p.zadanie(ctx, "initialize", map[string]any{
		"protocolVersion": wersjaProtokoluMcp,
		"capabilities":    map[string]any{},
		"clientInfo":      map[string]any{"name": "danaco-console", "version": "1"},
	}, czasUzgodnieniaMcp)
	if err != nil {
		return fmt.Errorf("uzgodnienie z serwerem programów nie powiodło się: %w", err)
	}
	return p.wyslij(map[string]any{"jsonrpc": "2.0", "method": "notifications/initialized"})
}

func (p *polaczenieMcp) wolajNarzedzie(ctx context.Context, narzedzie string, argumenty map[string]any,
	czekanie time.Duration) (string, error) {

	surowy, err := p.zadanie(ctx, "tools/call",
		map[string]any{"name": narzedzie, "arguments": argumenty}, czekanie)
	if err != nil {
		return "", err
	}
	var wynik wynikNarzedziaMcp
	if err := json.Unmarshal(surowy, &wynik); err != nil {
		return "", fmt.Errorf("odpowiedź serwera programów jest nieczytelna: %w", err)
	}
	var tekst strings.Builder
	for _, czesc := range wynik.Tresc {
		tekst.WriteString(czesc.Tekst)
	}
	if wynik.Blad {
		return tekst.String(), fmt.Errorf("serwer programów zgłosił błąd narzędzia %s: %s", narzedzie, tekst.String())
	}
	return tekst.String(), nil
}
