package core

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/crypto/ssh"

	"danacoconsole/shared"
)

// TestZdjecieWciagnietegoKluczaNieKasujeJegoPlikow mierzy skutek na dysku: klucz wciągnięty do
// wykazu ze ścieżki Operatora (na przykład ~/.ssh/id_ed25519) nie jest plikiem produktu, więc zdjęcie
// go z wykazu z prośbą o usunięcie plików nie może skasować oryginału. Kasuje się tylko klucz wytworzony
// przez rdzeń, leżący w jego katalogu kluczy.
func TestZdjecieWciagnietegoKluczaNieKasujeJegoPlikow(t *testing.T) {
	zmontowany, zycie, _ := zmontujDoPomiaruSkutku(t)

	_, tajny, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	blok, err := ssh.MarshalPrivateKey(tajny, "operator")
	if err != nil {
		t.Fatal(err)
	}
	sciezka := filepath.Join(t.TempDir(), "id_ed25519")
	if err := os.WriteFile(sciezka, pem.EncodeToMemory(blok), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(sciezka+".pub", []byte("ssh-ed25519 AAAA operator\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var wciagniety shared.TerminalKeyImportResponse
	wykonajUdana(t, zmontowany, zycie, shared.CommandTerminalKeyImport,
		shared.TerminalKeyImportRequest{Name: "klucz Operatora", Path: sciezka}, &wciagniety)

	prawda := true
	var zdjety shared.TerminalKeyRemoveResponse
	wykonajUdana(t, zmontowany, zycie, shared.CommandTerminalKeyRemove,
		shared.TerminalKeyRemoveRequest{KeyId: wciagniety.Key.Id, DeleteFiles: &prawda}, &zdjety)
	if !zdjety.Removed {
		t.Fatal("klucz nie został zdjęty z wykazu")
	}
	for _, plik := range []string{sciezka, sciezka + ".pub"} {
		if _, err := os.Stat(plik); err != nil {
			t.Errorf("zdjęcie wciągniętego klucza skasowało plik Operatora %s: %v", plik, err)
		}
	}
}
