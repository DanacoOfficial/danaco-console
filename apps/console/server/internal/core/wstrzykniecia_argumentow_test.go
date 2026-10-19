package core

import (
	"strings"
	"testing"

	"danacoconsole/shared"
)

// TestCzynnoscGitaOdmawiaWskazaniaOdMyslnika mierzy wiersz polecenia gita: repozytorium zdalne
// i gałąź z myślnikiem na początku weszłyby do gita jako przełącznik (`--upload-pack=...`
// uruchamia dowolny program), więc czynność odmawia, a zwykłe wskazanie przechodzi.
func TestCzynnoscGitaOdmawiaWskazaniaOdMyslnika(t *testing.T) {
	for _, czynnosc := range []shared.GitActionKind{
		shared.GitActionKindFetch, shared.GitActionKindPull, shared.GitActionKindPush,
	} {
		opis := czynnosciGita[czynnosc]
		for _, zadanie := range []shared.DeveloperGitActionRequest{
			{Action: czynnosc, Remote: wskaznikTekstu("--upload-pack=touch /tmp/pwn")},
			{Action: czynnosc, Remote: wskaznikTekstu("origin"), Branch: wskaznikTekstu("--receive-pack=sh")},
			{Action: czynnosc, Branch: wskaznikTekstu("-f")},
		} {
			if argumenty, err := opis.argumenty(zadanie); err == nil {
				t.Errorf("%s przepuściło wskazanie od myślnika, wiersz: %v", czynnosc, argumenty)
			}
		}
		argumenty, err := opis.argumenty(shared.DeveloperGitActionRequest{
			Action: czynnosc, Remote: wskaznikTekstu("origin"), Branch: wskaznikTekstu("main"),
		})
		if err != nil {
			t.Fatalf("%s odmówiło zwykłego wskazania: %v", czynnosc, err)
		}
		if n := len(argumenty); n < 3 || argumenty[n-2] != "origin" || argumenty[n-1] != "main" {
			t.Errorf("%s: wiersz %v nie kończy się wskazaniem origin main", czynnosc, argumenty)
		}
	}
}

// TestCelPowlokiNieMozeBycPrzelacznikiem mierzy wiersze uruchomienia powłok zdalnych i
// urządzeniowych: cel od myślnika (`-oProxyCommand=...`) odmawia, zwykły cel przechodzi.
func TestCelPowlokiNieMozeBycPrzelacznikiem(t *testing.T) {
	zly := "-oProxyCommand=touch /tmp/pwn"

	if _, err := argumentyPowlokiZdalnej(&kartaTerminala{celZdalny: zly}); err == nil {
		t.Error("powłoka ssh przyjęła cel będący przełącznikiem")
	}
	if _, err := argumentyPowlokiZdalnej(&kartaTerminala{celZdalny: "operator@host"}); err != nil {
		t.Errorf("powłoka ssh odmówiła zwykłego celu: %v", err)
	}
	// Cel z zmiennej środowiska karty idzie tą samą drogą.
	if _, err := argumentyPowlokiZdalnej(&kartaTerminala{
		srodowisko: map[string]string{zmiennaCeluSSH: zly}}); err == nil {
		t.Error("powłoka ssh przyjęła cel będący przełącznikiem ze zmiennej środowiska")
	}

	for _, przypadek := range []struct {
		powloka shared.TerminalShell
		karta   kartaTerminala
	}{
		{shared.TerminalShellTelnet, kartaTerminala{celZdalny: zly}},
		{shared.TerminalShellContainer, kartaTerminala{kontener: "--privileged"}},
		{shared.TerminalShellPod, kartaTerminala{pod: "-n"}},
		{shared.TerminalShellSerial, kartaTerminala{urzadzenie: "--help"}},
	} {
		definicja := powlokiUrzadzen[przypadek.powloka]
		if _, err := definicja.argumenty(&przypadek.karta, "echo"); err == nil {
			t.Errorf("powłoka %s przyjęła cel będący przełącznikiem", przypadek.powloka)
		}
	}
}

// TestNapisPowerShellPodwajaApostrofyTypograficzne mierzy ujęcie wartości w napis dosłowny
// PowerShella: PowerShell uznaje za apostrof także ‘ ’ ‚ ‛, więc każdy z nich musi być podwojony,
// inaczej nazwa pliku z cudzysłowem drukarskim zamyka napis i wchodzi w polecenie.
func TestNapisPowerShellPodwajaApostrofyTypograficzne(t *testing.T) {
	for wejscie, oczekiwane := range map[string]string{
		"zwykly":             `'zwykly'`,
		"O'Brien":            `'O''Brien'`,
		"plik’; calc; ’b":    `'plik’’; calc; ’’b'`,
		"‘a’‚b‛":             `'‘‘a’’‚‚b‛‛'`,
		`C:\Users\x\a b.pdf`: `'C:\Users\x\a b.pdf'`,
	} {
		if wynik := napisPowerShell(wejscie); wynik != oczekiwane {
			t.Errorf("napisPowerShell(%q) = %s, miało być %s", wejscie, wynik, oczekiwane)
		}
		if wynik := cudzyslowPowerShell(wejscie); !strings.HasPrefix(wynik, "'") || wynik != oczekiwane {
			t.Errorf("cudzyslowPowerShell(%q) = %s, miało być %s", wejscie, wynik, oczekiwane)
		}
	}
}
