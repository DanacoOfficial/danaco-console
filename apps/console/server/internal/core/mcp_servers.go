// Plik generuje wpis mcpServers dla serwera MCP mcp-danaco-pulpit-console z punktów dostępu rodzaju
// maszyna i nadań okna rozmowy, wraz z listą argumentów połączenia ssh.
package core

import (
	"encoding/json"
	"strings"

	"danacoconsole/server/internal/envvars"
	"danacoconsole/shared"
)

// Stałe serwera MCP konsoli odpowiadają dosłownie ustawieniom po stronie serwerowej tego serwera MCP tej platformy.
const (
	// PrefiksSerweraMcpKonsoli poprzedza identyfikator maszyny docelowej w kluczu wpisu mapy mcpServers tego serwera MCP.
	PrefiksSerweraMcpKonsoli = "mcp-danaco-pulpit-console-"
	// sciezkaUruchomieniaSerweraMcp to domyślna ścieżka skryptu uruchamiającego serwer MCP konsoli w trybie stdio
	// na maszynie docelowej (układ /danaco-* od migracji katalogów 07.10.2026); zmienna zmiennaSkryptuSerweraMcp ją zastępuje.
	sciezkaUruchomieniaSerweraMcp = "/danaco-server/danaco-projects/danaco-console/environments/production/current/services/console/desktop-mcp-server/uruchom-stdio.sh"
	// zmiennaSkryptuSerweraMcp wskazuje inną ścieżkę skryptu serwera MCP bez przebudowy rdzenia.
	zmiennaSkryptuSerweraMcp = "DANACO_MCP_SERVER_SCRIPT"
	// zmiennaKorzeniSerweraMcp przenosi nazwę zmiennej środowiskowej z korzeniami katalogów, poza które serwer MCP nie wychodzi.
	zmiennaKorzeniSerweraMcp = "DANACO_MCP_SERVER_ROOTS"
	// rozdzielnikKorzeniSerweraMcp rozdziela korzenie katalogów w wartości zmiennej środowiskowej tego serwera MCP konsoli.
	rozdzielnikKorzeniSerweraMcp = ":"
	// RodzajWpisuSerweraMcp to rodzaj połączenia MCP używany przez ten serwer MCP przy uruchomieniu procesu narzędzi konsoli.
	RodzajWpisuSerweraMcp = "stdio"
	// poleceniePolaczeniaSerweraMcp to program zestawiający połączenie ssh z maszyną docelową tego serwera MCP konsoli.
	poleceniePolaczeniaSerweraMcp = "ssh"
	// UzytkownikSerweraMcpDomyslny obowiązuje, gdy adres punktu dostępu nie niesie nazwy konta systemowego maszyny.
	UzytkownikSerweraMcpDomyslny = "danaco-official"
	// PortSerweraMcpDomyslny obowiązuje, gdy adres punktu dostępu nie niesie własnego numeru portu sieciowego maszyny.
	PortSerweraMcpDomyslny = "22"
	// NazwaMaszynyZastepcza obejmuje punkt bez znaku dopuszczalnego w kluczu wpisu mapy mcpServers tego serwera MCP konsoli.
	NazwaMaszynyZastepcza = "maszyna"
)

// Słownictwa trybu tu nie ma z zamysłem: jest ono własnością serwera MCP, nie kontraktu.

// WpisSerweraMcp to jedna pozycja mapy mcpServers opisująca sposób uruchomienia jednego serwera MCP tej konsoli platformy.
type WpisSerweraMcp struct {
	Type    string            `json:"type"`
	Command string            `json:"command"`
	Args    []string          `json:"args"`
	Env     map[string]string `json:"env,omitempty"`
}

// KonfiguracjaSerweraMcp to komplet wpisów mcpServers przekazywany procesowi modelu przy jego uruchomieniu na tej platformie.
type KonfiguracjaSerweraMcp struct {
	McpServers map[string]WpisSerweraMcp `json:"mcpServers"`
}

// NadanieSerweraMcp wiąże punkt dostępu z nadaniem okna rozmowy. Punkt mówi, gdzie
// stoi maszyna; nadanie mówi, w jakim trybie i do których korzeni sięga to
// jedno okno.
type NadanieSerweraMcp struct {
	Punkt   shared.AccessPoint
	Nadanie shared.AccessGrant
	// ArgumentTrybu jest słowem, jakim ten serwer MCP nazywa tryb nadania; napis pusty uruchamia sam skrypt.
	ArgumentTrybu string
}

// zlozKonfiguracjeSerweraMcp buduje komplet wpisów mcpServers dla nadań okna, pomijając nadania
// i punkty wygaszone oraz punkty rodzaju innego niż maszyna.
func zlozKonfiguracjeSerweraMcp(nadania []NadanieSerweraMcp) KonfiguracjaSerweraMcp {
	konfiguracja := KonfiguracjaSerweraMcp{McpServers: map[string]WpisSerweraMcp{}}
	for _, nadanie := range uporzadkowaneNadania(nadania) {
		klucz := kluczUnikalny(KluczWpisuSerweraMcp(nadanie.Punkt), konfiguracja.McpServers)
		konfiguracja.McpServers[klucz] = zlozWpisSerweraMcp(nadanie)
	}
	return konfiguracja
}

// TekstKonfiguracjiSerweraMcp zwraca konfigurację w postaci tekstu JSON gotowego do
// zapisania obok procesu modelu. Klucze mapy wychodzą uporządkowane, więc ten
// sam zbiór nadań zawsze daje ten sam tekst.
func TekstKonfiguracjiSerweraMcp(nadania []NadanieSerweraMcp) (string, error) {
	tresc, err := json.MarshalIndent(zlozKonfiguracjeSerweraMcp(nadania), "", "  ")
	if err != nil {
		return "", err
	}
	return string(tresc), nil
}

// zlozWpisSerweraMcp buduje jedną pozycję mapy mcpServers dla nadania okna rozmowy przez ten serwer MCP platformy.
func zlozWpisSerweraMcp(nadanie NadanieSerweraMcp) WpisSerweraMcp {
	adres := AdresSerweraMcp(nadanie.Punkt)
	wpis := WpisSerweraMcp{
		Type:    RodzajWpisuSerweraMcp,
		Command: poleceniePolaczeniaSerweraMcp,
		Args:    argumentyPolaczenia(adres, nadanie.ArgumentTrybu),
	}
	if korzenie := KorzenieNadania(nadanie); len(korzenie) > 0 {
		wpis.Env = map[string]string{
			zmiennaKorzeniSerweraMcp: strings.Join(korzenie, rozdzielnikKorzeniSerweraMcp),
		}
	}
	return wpis
}

// argumentyPolaczenia składa listę argumentów ssh; odwołanie do klucza wchodzi wyłącznie wtedy,
// gdy punkt je niesie, a tryb pusty daje wywołanie samego skryptu bez argumentu.
func argumentyPolaczenia(adres AdresPolaczeniaSerweraMcp, tryb string) []string {
	argumenty := []string{
		"-o", "BatchMode=yes",
		"-o", "StrictHostKeyChecking=accept-new",
		"-p", adres.Port,
	}
	if adres.Klucz != "" {
		argumenty = append(argumenty, "-i", adres.Klucz)
	}
	polecenie := SciezkaUruchomieniaSerweraMcp()
	if strings.TrimSpace(tryb) != "" {
		polecenie += " " + tryb
	}
	return append(argumenty, adres.Uzytkownik+"@"+adres.Host, polecenie)
}

// SciezkaUruchomieniaSerweraMcp zwraca ścieżkę skryptu serwera MCP na maszynie docelowej: wskazanie ze zmiennej
// DANACO_MCP_SERVER_SCRIPT, a bez niego ścieżkę domyślną układu /danaco-*.
func SciezkaUruchomieniaSerweraMcp() string {
	if wskazanie := strings.TrimSpace(envvars.Getenv(zmiennaSkryptuSerweraMcp)); wskazanie != "" {
		return wskazanie
	}
	return sciezkaUruchomieniaSerweraMcp
}
