// Atrapa serwera MCP danaco-programy dla sprawdzianów toru: test uruchamia samego siebie jako proces serwera
// i naprawdę wykonuje polecenie powłoką w katalogu tymczasowym ze zmiennymi WE i WY, tak jak robi to nexus.
package zewnetrzne

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
)

const (
	zmiennaMock           = "MOCK_SERWERA_MCP"
	zmiennaProgramowMock  = "MOCK_PROGRAMY"
	zmiennaDziennikaMock  = "MOCK_DZIENNIK"
	zmiennaKataloguBinAtr = "MOCK_BIN"
	zmiennaNiedostepnosci = "MOCK_NIEDOSTEPNY"
	zmiennaPadnieciaPo    = "MOCK_PADNIJ_PO"
	zmiennaLimituMock     = "MOCK_LIMIT_S"
	zmiennaPustegoWykazu  = "MOCK_WYKAZ_BLEDNY"
)

func TestMockSerweraMcp(t *testing.T) {
	if os.Getenv(zmiennaMock) != "1" {
		t.Skip("proces pomocniczy atrapy serwera MCP, uruchamiany przez sprawdziany toru")
	}
	mock := &mockSerwera{wyjscie: bufio.NewWriter(os.Stdout)}
	czytnik := bufio.NewReaderSize(os.Stdin, 1<<20)
	for {
		linia, err := czytnik.ReadBytes('\n')
		if len(strings.TrimSpace(string(linia))) > 0 {
			mock.obsluz(linia)
		}
		if err != nil {
			mock.czekaj()
			os.Exit(0)
		}
	}
}

type mockSerwera struct {
	mu      sync.Mutex
	wyjscie *bufio.Writer
	watki   sync.WaitGroup
	wywolan int
}

func (a *mockSerwera) czekaj() { a.watki.Wait() }

func (a *mockSerwera) odpowiedz(id any, wynik any) {
	a.mu.Lock()
	defer a.mu.Unlock()
	bajty, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "result": wynik})
	a.wyjscie.Write(append(bajty, '\n'))
	a.wyjscie.Flush()
}

func (a *mockSerwera) tekst(id any, tekst string) {
	a.odpowiedz(id, map[string]any{
		"content": []map[string]string{{"type": "text", "text": tekst}}, "isError": false,
	})
}

func (a *mockSerwera) obsluz(linia []byte) {
	var zadanie struct {
		Id     any            `json:"id"`
		Metoda string         `json:"method"`
		Params map[string]any `json:"params"`
	}
	if json.Unmarshal(linia, &zadanie) != nil || zadanie.Id == nil {
		return
	}
	switch zadanie.Metoda {
	case "initialize":
		a.odpowiedz(zadanie.Id, map[string]any{"protocolVersion": wersjaProtokoluMcp,
			"serverInfo": map[string]string{"name": "atrapa"}})
	case "tools/call":
		nazwa, _ := zadanie.Params["name"].(string)
		argumenty, _ := zadanie.Params["arguments"].(map[string]any)
		a.watki.Add(1)
		go func() {
			defer a.watki.Done()
			a.narzedzie(zadanie.Id, nazwa, argumenty)
		}()
	}
}

func (a *mockSerwera) narzedzie(id any, nazwa string, argumenty map[string]any) {
	switch nazwa {
	case "dzialy":
		if os.Getenv(zmiennaPustegoWykazu) == "1" {
			a.tekst(id, "Działy katalogu (0 poleceń, 0 skilli):")
			return
		}
		wiersze := []string{"Działy katalogu:"}
		for _, dzial := range strings.Split(os.Getenv(zmiennaProgramowMock), ";") {
			czesci := strings.SplitN(dzial, ":", 2)
			if len(czesci) == 2 {
				wiersze = append(wiersze, fmt.Sprintf("- %s (%d): opis działu", czesci[0], len(strings.Split(czesci[1], ","))))
			}
		}
		a.tekst(id, strings.Join(wiersze, "\n"))
	case "lista":
		szukany, _ := argumenty["dzial"].(string)
		wiersze := []string{"Dział " + szukany + ":"}
		for _, dzial := range strings.Split(os.Getenv(zmiennaProgramowMock), ";") {
			czesci := strings.SplitN(dzial, ":", 2)
			if len(czesci) == 2 && czesci[0] == szukany {
				for _, program := range strings.Split(czesci[1], ",") {
					wiersze = append(wiersze, "- "+program+": opis programu")
				}
			}
		}
		a.tekst(id, strings.Join(wiersze, "\n"))
	case "uruchom":
		a.uruchom(id, argumenty)
	}
}

func (a *mockSerwera) uruchom(id any, argumenty map[string]any) {
	polecenie, _ := argumenty["polecenie"].(string)
	if dziennik := os.Getenv(zmiennaDziennikaMock); dziennik != "" {
		if plik, err := os.OpenFile(dziennik, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600); err == nil {
			fmt.Fprintln(plik, polecenie)
			plik.Close()
		}
	}
	if os.Getenv(zmiennaNiedostepnosci) == "1" {
		a.tekst(id, "Nie mogę połączyć się z danaco-nexus (ssh danaco-nexus id -un). Sprawdź klucz techniczny konta.")
		return
	}
	limit := "60"
	if ustawiony := os.Getenv(zmiennaLimituMock); ustawiony != "" {
		limit = ustawiony
	}
	zadanie, _ := os.MkdirTemp("", "atrapa-nexus-")
	we, wy := filepath.Join(zadanie, "we"), filepath.Join(zadanie, "wy")
	os.MkdirAll(we, 0o755)
	os.MkdirAll(wy, 0o755)
	pliki, _ := argumenty["pliki"].([]any)
	for _, plik := range pliki {
		exec.Command("cp", "-a", plik.(string), we+"/").Run()
	}
	polecenieOs := exec.Command("bash", "-c", "cd "+wy+" && timeout "+limit+" bash -c "+shellQuote(polecenie))
	polecenieOs.Env = append(os.Environ(), "WE="+we, "WY="+wy, "PATH="+os.Getenv(zmiennaKataloguBinAtr)+":"+os.Getenv("PATH"))
	wyjscie, err := polecenieOs.Output()
	kod := 0
	if blad, ok := err.(*exec.ExitError); ok {
		kod = blad.ExitCode()
	}
	wyniki, _ := argumenty["wyniki_do"].(string)
	os.MkdirAll(wyniki, 0o755)
	exec.Command("cp", "-a", wy+"/.", wyniki+"/").Run()

	tekst := fmt.Sprintf("Zadanie %s na danaco-nexus (zdalnie): kod wyjścia %d, czas 0.1 s.", filepath.Base(zadanie), kod)
	if len(wyjscie) > 0 {
		tekst += "\n\n--- stdout ---\n" + string(wyjscie)
	}
	os.RemoveAll(zadanie)
	a.tekst(id, tekst)

	a.mu.Lock()
	a.wywolan++
	padnij, _ := strconv.Atoi(os.Getenv(zmiennaPadnieciaPo))
	zamknij := padnij > 0 && a.wywolan >= padnij
	a.mu.Unlock()
	if zamknij {
		os.Exit(1)
	}
}

func shellQuote(tekst string) string {
	return "'" + strings.ReplaceAll(tekst, "'", `'\''`) + "'"
}

type srodowiskoMock struct {
	bin      string
	dziennik string
}

// Włącza tor na atrapie serwera; polecenia „nexusa" są skryptami w katalogu bin.
func uruchomTorPrzyMock(t *testing.T, programy string, opcje map[string]string) srodowiskoMock {
	t.Helper()
	katalog := t.TempDir()
	bin := filepath.Join(katalog, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv(zmiennaMock, "1")
	t.Setenv(zmiennaProgramowMock, programy)
	t.Setenv(zmiennaKataloguBinAtr, bin)
	dziennik := filepath.Join(katalog, "dziennik.txt")
	t.Setenv(zmiennaDziennikaMock, dziennik)
	for klucz, wartosc := range opcje {
		t.Setenv(klucz, wartosc)
	}
	err := WlaczTor(UstawieniaToru{
		SerwerMCP:   "-test.run=^TestMockSerweraMcp$",
		Interpreter: os.Args[0],
	})
	if err != nil {
		t.Fatalf("nie można włączyć toru: %v", err)
	}
	t.Cleanup(WylaczTor)
	return srodowiskoMock{bin: bin, dziennik: dziennik}
}

func (s srodowiskoMock) program(t *testing.T, nazwa, tresc string) {
	t.Helper()
	sciezka := filepath.Join(s.bin, nazwa)
	if err := os.WriteFile(sciezka, []byte("#!/bin/bash\n"+tresc+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
}

func (s srodowiskoMock) polecenia(t *testing.T) string {
	t.Helper()
	bajty, _ := os.ReadFile(s.dziennik)
	return string(bajty)
}
