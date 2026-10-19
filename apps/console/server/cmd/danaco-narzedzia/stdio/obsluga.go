package stdio

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// zakonczenieWiersza oddziela wywołania na wejściu i odpowiedzi na wyjściu.
// Jeden wiersz = jedno wywołanie JSON-RPC.
const zakonczenieWiersza = '\n'

// Obsluguj prowadzi rozmowę z procesem modelu aż do wyczerpania wejścia albo
// zamknięcia kontekstu. Żaden pojedynczy komunikat nieczytelny albo błędny nie
// kończy pracy serwera przedwcześnie.
func Obsluguj(kontekst context.Context, katalog Katalog, wejscie io.Reader, wyjscie io.Writer) error {
	strumien := czytajWiersze(kontekst, wejscie)
	pisarz := json.NewEncoder(wyjscie)
	for {
		var przyjety odczytWiersza
		select {
		case <-kontekst.Done():
			return nil
		case p, otwarty := <-strumien:
			if !otwarty {
				return nil
			}
			przyjety = p
		}
		wiersz, err := przyjety.dane, przyjety.err
		if errors.Is(err, errWierszZaDlugi) {
			if err := pisarz.Encode(bledem(json.RawMessage("null"), kodZlyKomunikat, err.Error())); err != nil {
				return fmt.Errorf("stdio: zapis odpowiedzi: %w", err)
			}
			continue
		}
		if odpowiedz, jest := rozstrzygnij(kontekst, katalog, wiersz); jest {
			if err := pisarz.Encode(odpowiedz); err != nil {
				return fmt.Errorf("stdio: zapis odpowiedzi: %w", err)
			}
		}
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("stdio: odczyt wywołania: %w", err)
		}
	}
}

// granicaWierszaWejscia ogranicza długość jednego wywołania na wejściu.
const granicaWierszaWejscia = 8 << 20

// errWierszZaDlugi mówi, że wiersz wejścia przekroczył granicę; reszta wiersza
// zostaje odrzucona, a serwer pracuje dalej.
var errWierszZaDlugi = errors.New("wywołanie przekracza dozwoloną długość wiersza")

type odczytWiersza struct {
	dane []byte
	err  error
}

// czytajWiersze czyta wejście w osobnej goroutinie, żeby zamknięcie kontekstu
// zatrzymywało serwer także wtedy, gdy wejście milczy.
func czytajWiersze(kontekst context.Context, wejscie io.Reader) <-chan odczytWiersza {
	strumien := make(chan odczytWiersza)
	go func() {
		defer close(strumien)
		czytnik := bufio.NewReader(wejscie)
		for {
			wiersz, err := czytajWierszOgraniczony(czytnik)
			if len(wiersz) > 0 || err != nil {
				select {
				case strumien <- odczytWiersza{dane: wiersz, err: err}:
				case <-kontekst.Done():
					return
				}
			}
			if err != nil && !errors.Is(err, errWierszZaDlugi) {
				return
			}
		}
	}()
	return strumien
}

// czytajWierszOgraniczony czyta wiersz do granicy; po jej przekroczeniu
// odrzuca resztę wiersza i zgłasza errWierszZaDlugi.
func czytajWierszOgraniczony(czytnik *bufio.Reader) ([]byte, error) {
	var wiersz []byte
	zaDlugi := false
	for {
		kawalek, err := czytnik.ReadSlice(zakonczenieWiersza)
		if !zaDlugi {
			wiersz = append(wiersz, kawalek...)
			if len(wiersz) > granicaWierszaWejscia {
				wiersz, zaDlugi = nil, true
			}
		}
		if errors.Is(err, bufio.ErrBufferFull) {
			continue
		}
		if zaDlugi {
			return nil, errWierszZaDlugi
		}
		return wiersz, err
	}
}

// rozstrzygnij zamienia jeden wiersz wejścia na odpowiedź. Zwraca fałsz dla
// wiersza pustego i dla zawiadomienia — obie rzeczy przechodzą bez odpowiedzi.
func rozstrzygnij(kontekst context.Context, katalog Katalog, wiersz []byte) (odpowiedz, bool) {
	wiersz = bytes.TrimSpace(wiersz)
	if len(wiersz) == 0 {
		return odpowiedz{}, false
	}
	var z zadanie
	if err := json.Unmarshal(wiersz, &z); err != nil {
		// Identyfikator nieczytelny w komunikacie daje odpowiedź z identyfikatorem pustym.
		return bledem(json.RawMessage("null"), kodZlyKomunikat,
			"wywołanie niezgodne z JSON-RPC: "+err.Error()), true
	}
	if z.Metoda == "" {
		return bledem(identyfikatorAlboPusty(z.Id), kodZlyKomunikat, "wywołanie bez pola method"), true
	}
	return odpowiedzNaMetode(kontekst, katalog, z)
}

// identyfikatorAlboPusty zwraca identyfikator wywołania albo wartość pustą,
// gdy wywołanie go nie niosło.
func identyfikatorAlboPusty(id json.RawMessage) json.RawMessage {
	if len(id) == 0 {
		return json.RawMessage("null")
	}
	return id
}
