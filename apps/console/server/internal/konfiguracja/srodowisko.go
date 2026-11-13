package konfiguracja

import (
	"fmt"
	"strconv"
)

// Nazwy zmiennych środowiska ustalających konfigurację rdzenia.
// Nazwy są polskie tak samo jak pola konfiguracji, którym odpowiadają,
// i zgodne ze wzorcem `apps/console/.env.example`.
const (
	zmiennaRola           = "DANACO_ROLE"
	zmiennaPort           = "DANACO_PORT"
	zmiennaKatalogDanych  = "DANACO_DATA_DIR"
	zmiennaKatalogKlienta = "DANACO_CLIENT_DIR"
	zmiennaKatalogProfili = "DANACO_PROFILES_DIR"
	// Nazwy zmiennych brzegu transportu: adres nasłuchu, wystawienie na
	// wszystkie interfejsy, certyfikat i klucz TLS, pochodzenia i wymóg
	// logowania.
	zmiennaAdres               = "DANACO_ADDRESS"
	zmiennaWszystkieInterfejsy = "DANACO_ALL_INTERFACES"
	zmiennaCertyfikatTLS       = "DANACO_TLS_CERTIFICATE"
	zmiennaKluczTLS            = "DANACO_TLS_KEY"
	zmiennaPochodzenia         = "DANACO_ORIGINS"
	zmiennaWymogLogowania      = "DANACO_LOGIN_REQUIRED"
	// Zniesienie bramki i sekret nawiązania czyta warstwa transportu wprost
	// ze środowiska procesu (transport.ZmiennaZniesieniaBramki,
	// transport.ZmiennaSekretuNawiazania); tu stoją kopie nazw na potrzeby
	// wykazu, bo konfiguracja nie importuje transportu.
	zmiennaZniesienieBramki = "DANACO_GATE_DISABLED"
	zmiennaSekretNawiazania = "DANACO_HANDSHAKE_SECRET"
	// Klucz szyfrowania magazynu poświadczeń (`encryption.key`); czyta go pakiet dane. Puste = klucz
	// własny rdzenia w katalogu danych.
	zmiennaKluczaSzyfrowania = "DANACO_ENCRYPTION_KEY"

	// Konto nadawcze platformy, nie skrzynka operatora. Idą nim dwa listy
	// systemowe: potwierdzenie adresu przy rejestracji i droga odzyskania
	// konta. Jest osobne od skrzynki operatora, aby utrata dostępu do niej
	// nie odcinała drogi odzyskania.
	zmiennaNadawcaHost       = "DANACO_SENDER_HOST"
	zmiennaNadawcaPort       = "DANACO_SENDER_PORT"
	zmiennaNadawcaUzytkownik = "DANACO_SENDER_USER"
	zmiennaNadawcaSekret     = "DANACO_SENDER_SECRET"
	zmiennaNadawcaAdres      = "DANACO_SENDER_ADDRESS"
	zmiennaNadawcaNazwa      = "DANACO_SENDER_NAME"
	zmiennaNadawcaStartTLS   = "DANACO_SENDER_STARTTLS"

	// Globalna zgoda na zejście skrzynek poczty Operatora (IMAP i SMTP) do
	// jawnego tekstu, gdy serwer nie oferuje STARTTLS. Nazwa jest zgodna z
	// DANACO_MAIL_*, które mailbox/rozpoznanie.go czyta przy rozpoznawaniu
	// konta; pakiet mailbox niesie jej kopię (mailbox.ZmiennaJawnegoTekstu) na
	// potrzeby komunikatów o błędach.
	zmiennaPocztaJawnyTekst = "DANACO_MAIL_PLAINTEXT"

	// Publiczny adres Konsoli, pod ktory kieruja odsylacze z listow.
	// Osobny od DANACO_ADDRESS, ktory niesie gniazdo nasluchu rdzenia.
	zmiennaAdresKonsoli = "DANACO_CONSOLE_ADDRESS"
)

// ZmienneSrodowiska zwraca nazwy zmiennych czytanych przez rdzeń
// w kolejności prezentacji. Jest to jedyny wykaz tych nazw: zasila pomoc
// wiersza poleceń i sprawdzenie zgodności ze wzorcem .env.example.
func ZmienneSrodowiska() []string {
	return []string{
		zmiennaRola, zmiennaPort, zmiennaKatalogDanych,
		zmiennaKatalogKlienta, zmiennaKatalogProfili,
		zmiennaAdres, zmiennaWszystkieInterfejsy,
		zmiennaCertyfikatTLS, zmiennaKluczTLS, zmiennaPochodzenia,
		zmiennaWymogLogowania, zmiennaZniesienieBramki, zmiennaSekretNawiazania,
		zmiennaKluczaSzyfrowania, zmiennaAdresKonsoli,
		zmiennaNadawcaHost, zmiennaNadawcaPort, zmiennaNadawcaUzytkownik,
		zmiennaNadawcaSekret, zmiennaNadawcaAdres, zmiennaNadawcaNazwa,
		zmiennaNadawcaStartTLS, zmiennaPocztaJawnyTekst,
	}
}

// zastosujSrodowisko nakłada na konfigurację wartości ze zmiennych środowiska.
// Zmienna nieustawiona lub pusta pozostawia wartość dotychczasową.
func zastosujSrodowisko(kon *Konfiguracja, odczyt func(string) string) error {
	if tekst := odczyt(zmiennaRola); tekst != "" {
		rola, err := RolaZTekstu(tekst)
		if err != nil {
			return fmt.Errorf("%s: %w", zmiennaRola, err)
		}
		kon.Rola = rola
	}
	if tekst := odczyt(zmiennaPort); tekst != "" {
		port, err := strconv.Atoi(tekst)
		if err != nil {
			return fmt.Errorf("%s: wartość %q nie jest liczbą", zmiennaPort, tekst)
		}
		kon.Port = port
	}
	if katalog := odczyt(zmiennaKatalogDanych); katalog != "" {
		kon.KatalogDanych = katalog
	}
	if katalog := odczyt(zmiennaKatalogKlienta); katalog != "" {
		kon.KatalogKlienta = katalog
	}
	if katalog := odczyt(zmiennaKatalogProfili); katalog != "" {
		kon.KatalogProfili = katalog
	}
	if adres := odczyt(zmiennaAdres); adres != "" {
		kon.Adres = adres
	}
	if adres := odczyt(zmiennaAdresKonsoli); adres != "" {
		kon.AdresKonsoli = adres
	}
	if host := odczyt(zmiennaNadawcaHost); host != "" {
		kon.NadawcaHost = host
	}
	if tekst := odczyt(zmiennaNadawcaPort); tekst != "" {
		port, err := strconv.Atoi(tekst)
		if err != nil {
			return fmt.Errorf("%s: wartość %q nie jest liczbą", zmiennaNadawcaPort, tekst)
		}
		if port < 1 || port > 65535 {
			return fmt.Errorf("%s: port %d poza zakresem 1-65535", zmiennaNadawcaPort, port)
		}
		kon.NadawcaPort = port
	}
	if uzytkownik := odczyt(zmiennaNadawcaUzytkownik); uzytkownik != "" {
		kon.NadawcaUzytkownik = uzytkownik
	}
	if sekret := odczyt(zmiennaNadawcaSekret); sekret != "" {
		kon.NadawcaSekret = sekret
	}
	if adres := odczyt(zmiennaNadawcaAdres); adres != "" {
		kon.NadawcaAdres = adres
	}
	if nazwa := odczyt(zmiennaNadawcaNazwa); nazwa != "" {
		kon.NadawcaNazwa = nazwa
	}
	if tekst := odczyt(zmiennaNadawcaStartTLS); tekst != "" {
		// Wartość nieczytelna zatrzymuje start, zamiast po cichu znaczyć nie.
		startTLS, err := strconv.ParseBool(tekst)
		if err != nil {
			return fmt.Errorf("%s: wartość %q nie jest wartością logiczną (true|false)",
				zmiennaNadawcaStartTLS, tekst)
		}
		kon.NadawcaStartTLS = &startTLS
	}
	if tekst := odczyt(zmiennaPocztaJawnyTekst); tekst != "" {
		// Zgoda na jawny tekst jest wyborem świadomym: wartość nieczytelna
		// zatrzymuje start, zamiast po cichu znaczyć tak albo nie.
		jawny, err := strconv.ParseBool(tekst)
		if err != nil {
			return fmt.Errorf("%s: wartość %q nie jest wartością logiczną (1|true|0|false)",
				zmiennaPocztaJawnyTekst, tekst)
		}
		kon.PocztaJawnyTekst = jawny
	}
	if tekst := odczyt(zmiennaWszystkieInterfejsy); tekst != "" {
		// Wartość nieczytelna zatrzymuje start, zamiast po cichu znaczyć nie,
		// jak przy wystawieniu na sieć.
		wszystkie, err := strconv.ParseBool(tekst)
		if err != nil {
			return fmt.Errorf("%s: wartość %q nie jest wartością logiczną (true|false)",
				zmiennaWszystkieInterfejsy, tekst)
		}
		kon.WszystkieInterfejsy = wszystkie
	}
	if plik := odczyt(zmiennaCertyfikatTLS); plik != "" {
		kon.CertyfikatTLS = plik
	}
	if plik := odczyt(zmiennaKluczTLS); plik != "" {
		kon.KluczTLS = plik
	}
	if tekst := odczyt(zmiennaWymogLogowania); tekst != "" {
		// Wartość nieczytelna zatrzymuje start z tego samego powodu, co
		// wystawienie na wszystkie interfejsy.
		wymog, err := strconv.ParseBool(tekst)
		if err != nil {
			return fmt.Errorf("%s: wartość %q nie jest wartością logiczną (true|false)",
				zmiennaWymogLogowania, tekst)
		}
		kon.WymogLogowania = &wymog
	}
	if wykaz := odczyt(zmiennaPochodzenia); wykaz != "" {
		kon.PochodzeniaDozwolone = wykazPoPrzecinku(wykaz)
	}
	return nil
}
