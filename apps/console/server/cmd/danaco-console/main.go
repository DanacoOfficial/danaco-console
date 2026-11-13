// Punkt wejścia rdzenia Danaco Console: wyłącznie kompozycja — wczytanie
// konfiguracji, przygotowanie katalogu danych, otwarcie trwałości, złożenie
// rdzenia i praca torów aż do sygnału zatrzymania.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"danacoconsole/server/cmd/danaco-console/uruchomienie"
	"danacoconsole/server/internal/core"
	"danacoconsole/server/internal/envvars"
	"danacoconsole/server/internal/konfiguracja"
	"danacoconsole/server/internal/remote"
	"danacoconsole/server/internal/store"
	"danacoconsole/server/internal/zewnetrzne"
)

func main() {
	// Dziennik idzie na wyjście diagnostyczne, bo wyjście standardowe niesie kontrakt roli agent.
	dziennik := log.New(os.Stderr, "danaco-console ", log.LstdFlags)
	// Jedno wyjście z błędem: log.Fatalf pomijałby zarejestrowane defer
	// (zamknięcie bazy, wyłączenie toru programów), więc kończy dopiero main.
	if err := uruchom(dziennik); err != nil {
		dziennik.Fatalf("%v", err)
	}
}

func uruchom(dziennik *log.Logger) error {

	// Tor programów wchodzi przed wykazem zależności, bo wykaz pyta o programy na serwerze programów.
	wlaczono, err := zewnetrzne.WlaczZeSrodowiska()
	if err != nil {
		return fmt.Errorf("tor programów: %w", err)
	}
	if wlaczono {
		defer zewnetrzne.WylaczTor()
		dziennik.Printf("tor programów włączony: programy i modele z katalogu na danaco-nexus")
	}

	// Tryb wypisania wykazu zależności stoi przed odczytem konfiguracji, bo wykaz nie potrzebuje bazy.
	if core.ZadanoWykazZaleznosci(os.Args[1:]) {
		if err := core.WypiszWykazZaleznosci(os.Stdout); err != nil {
			return fmt.Errorf("wykaz zależności: %w", err)
		}
		return nil
	}
	if core.ZadanoWykazMowy(os.Args[1:]) {
		if err := core.WypiszWykazMowy(os.Stdout); err != nil {
			return fmt.Errorf("wykaz mowy: %w", err)
		}
		return nil
	}

	kon, err := konfiguracja.Wczytaj(os.Args[1:], envvars.Getenv)
	if errors.Is(err, flag.ErrHelp) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("konfiguracja: %w", err)
	}
	if err := konfiguracja.PrzygotujKatalogDanych(kon.KatalogDanych); err != nil {
		return fmt.Errorf("katalog danych: %w", err)
	}

	baza, err := store.Otworz(kon.SciezkaBazy())
	if err != nil {
		return fmt.Errorf("trwałość: %w", err)
	}
	defer baza.Zamknij()

	// Kontrola spójności zaraz po otwarciu: uszkodzona baza nie może nieść rdzenia, więc zatrzymuje start.
	if err := baza.SprawdzSpojnosc(); err != nil {
		return fmt.Errorf("spójność bazy: %w", err)
	}

	// Wpięcie toru do hosta zdalnego następuje tutaj, bo plik SQLite ma jedną pulę połączeń w procesie.
	remote.Zasil(baza.DB)

	kontekst, zatrzymaj := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer zatrzymaj()

	zmontowany, err := core.Zmontuj(kontekst, core.Montaz{
		Konfiguracja:   kon,
		Baza:           baza,
		Dziennik:       dziennik,
		KatalogKlienta: kon.KatalogKlienta,
		KatalogProfili: kon.KatalogProfili,
	})
	if err != nil {
		return fmt.Errorf("montaż rdzenia: %w", err)
	}
	defer zmontowany.Zamknij()

	dziennik.Printf("start: %s baza=%s", kon.Opis(), baza.Sciezka)
	otoczenie := uruchomienie.Otoczenie{Wejscie: os.Stdin, Wyjscie: os.Stdout, Dziennik: dziennik}
	if err := uruchomienie.Wedlug(kontekst, kon.Rola, zmontowany.Rdzen, otoczenie); err != nil {
		dziennik.Printf("zatrzymanie: %v", err)
	}
	dziennik.Print("zatrzymanie: rdzeń zamknięty")
	return nil
}
