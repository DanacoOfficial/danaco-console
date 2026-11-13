package core

import (
	"strconv"
	"strings"

	"danacoconsole/shared"
)

// AdresPolaczeniaSerweraMcp to rozłożony adres maszyny: konto, nazwa hosta, port
// i odwołanie do klucza. Odwołanie, nie treść klucza — poświadczenie zostaje
// w magazynie poświadczeń i nigdy nie przechodzi przez tę strukturę.
type AdresPolaczeniaSerweraMcp struct {
	Uzytkownik string
	Host       string
	Port       string
	Klucz      string
}

// AdresSerweraMcp wyprowadza adres połączenia z punktu dostępu. Pierwszeństwo ma pole endpoint, bo
// tylko ono niesie konto i port; pole host uzupełnia nazwę maszyny, gdy endpoint jej nie podał.
func AdresSerweraMcp(punkt shared.AccessPoint) AdresPolaczeniaSerweraMcp {
	adres := AdresPolaczeniaSerweraMcp{
		Uzytkownik: UzytkownikSerweraMcpDomyslny,
		Port:       PortSerweraMcpDomyslny,
		Host:       tekstPunktu(punkt.Host),
		Klucz:      tekstPunktu(punkt.CredentialRef),
	}
	rozlozAdres(&adres, tekstPunktu(punkt.Endpoint))
	if adres.Host == "" {
		adres.Host = tekstPunktu(punkt.Host)
	}
	if adres.Host == "" {
		adres.Host = identyfikatorMaszyny(punkt)
	}
	return adres
}

// rozlozAdres rozbiera zapis [ssh://][konto@]host[:port] na części. Zapis pusty
// zostawia adres bez zmian.
func rozlozAdres(adres *AdresPolaczeniaSerweraMcp, endpoint string) {
	reszta := strings.TrimSpace(endpoint)
	reszta = strings.TrimPrefix(reszta, "ssh://")
	if reszta == "" {
		return
	}
	if podzial := strings.LastIndex(reszta, "@"); podzial >= 0 {
		if konto := strings.TrimSpace(reszta[:podzial]); konto != "" {
			adres.Uzytkownik = konto
		}
		reszta = reszta[podzial+1:]
	}
	if podzial := strings.LastIndex(reszta, ":"); podzial >= 0 {
		if port := strings.TrimSpace(reszta[podzial+1:]); portPoprawny(port) {
			adres.Port = port
			reszta = reszta[:podzial]
		}
	}
	if host := strings.TrimSpace(reszta); host != "" {
		adres.Host = host
	}
}

// portPoprawny odpowiada, czy tekst jest numerem portu. Zapis niebędący
// numerem nie jest portem — bywa częścią adresu IPv6 albo ścieżki.
func portPoprawny(tekst string) bool {
	numer, err := strconv.Atoi(tekst)
	return err == nil && numer > 0 && numer <= 65535
}

// KluczWpisuSerweraMcp zwraca klucz pozycji `mcpServers` dla punktu dostępu:
// stały prefiks serwera MCP konsoli i identyfikator maszyny.
func KluczWpisuSerweraMcp(punkt shared.AccessPoint) string {
	return PrefiksSerweraMcpKonsoli + identyfikatorMaszyny(punkt)
}

// identyfikatorMaszyny wyprowadza człon rozróżniający klucz wpisu. Pierwszeństwo ma nazwa serwera MCP
// po stronie klienta, dalej nazwa hosta, a na końcu identyfikator wiersza punktu — zawsze niepusty.
func identyfikatorMaszyny(punkt shared.AccessPoint) string {
	kandydaci := []string{
		strings.TrimPrefix(tekstPunktu(punkt.BridgeName), PrefiksSerweraMcpKonsoli),
		tekstPunktu(punkt.Host),
		punkt.Id,
	}
	for _, kandydat := range kandydaci {
		if nazwa := nazwaKluczaSerweraMcp(kandydat); nazwa != "" {
			return nazwa
		}
	}
	return NazwaMaszynyZastepcza
}

// nazwaKluczaSerweraMcp sprowadza tekst do postaci bezpiecznej dla klucza wpisu: małe litery, cyfry
// i kreska. Znak spoza tego zbioru jest zamieniany na kreskę, a nie przenoszony.
func nazwaKluczaSerweraMcp(tekst string) string {
	budowana := strings.Builder{}
	for _, znak := range strings.ToLower(strings.TrimSpace(tekst)) {
		switch {
		case znak >= 'a' && znak <= 'z', znak >= '0' && znak <= '9':
			budowana.WriteRune(znak)
		default:
			budowana.WriteRune('-')
		}
	}
	return strings.Trim(scalKreski(budowana.String()), "-")
}

// scalKreski zamienia ciąg kilku kolejnych kresek w kluczu wpisu na jedną kreskę bez powtórzeń tego znaku.
func scalKreski(tekst string) string {
	for strings.Contains(tekst, "--") {
		tekst = strings.ReplaceAll(tekst, "--", "-")
	}
	return tekst
}

// tekstPunktu zwraca przyciętą treść pola opcjonalnego kontraktu. Odczyt
// wskaźnika należy do wartoscTekstu z adaptera ustawień — tu dokładane jest
// wyłącznie przycięcie białych znaków.
func tekstPunktu(wskaznik *string) string {
	return strings.TrimSpace(wartoscTekstu(wskaznik))
}
