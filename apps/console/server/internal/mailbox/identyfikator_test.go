package mailbox

import (
	"testing"

	"github.com/emersion/go-imap/v2"
)

func TestIdentyfikatorPostacStarszaDziala(t *testing.T) {
	folder, uid, waznosc, err := rozbierzIdentyfikatorZWaznoscia("INBOX:42")
	if err != nil || folder != "INBOX" || uid != 42 || waznosc != 0 {
		t.Fatalf("postać starsza: %q %d %d %v", folder, uid, waznosc, err)
	}
}

func TestIdentyfikatorZWaznosciaObiegowy(t *testing.T) {
	id := zlozIdentyfikatorZWaznoscia("Praca:2024", 7, 99)
	if id != "Praca:2024:99@7" {
		t.Fatalf("zła postać: %q", id)
	}
	folder, uid, waznosc, err := rozbierzIdentyfikatorZWaznoscia(id)
	if err != nil || folder != "Praca:2024" || uid != 99 || waznosc != 7 {
		t.Fatalf("obieg: %q %d %d %v", folder, uid, waznosc, err)
	}
	if f, u, err := rozbierzIdentyfikator(id); err != nil || f != "Praca:2024" || u != 99 {
		t.Fatalf("wrapper: %q %d %v", f, u, err)
	}
	if zlozIdentyfikatorZWaznoscia("INBOX", 0, 5) != "INBOX:5" {
		t.Fatal("brak ważności zostawia postać starszą")
	}
}

func TestIdentyfikatorNieczytelnaWaznosc(t *testing.T) {
	for _, id := range []string{"INBOX:5@", "INBOX:5@x", "INBOX:5@0", "INBOX:@3"} {
		if _, _, _, err := rozbierzIdentyfikatorZWaznoscia(id); err == nil {
			t.Errorf("%q powinien być odrzucony", id)
		}
	}
}

func TestSprawdzWaznoscUID(t *testing.T) {
	wybrany := &imap.SelectData{UIDValidity: 10}
	if err := sprawdzWaznoscUID("INBOX:1@10", 10, wybrany); err != nil {
		t.Errorf("zgodna ważność: %v", err)
	}
	if err := sprawdzWaznoscUID("INBOX:1", 0, wybrany); err != nil {
		t.Errorf("postać starsza nie jest kontrolowana: %v", err)
	}
	if err := sprawdzWaznoscUID("INBOX:1@9", 9, wybrany); err == nil {
		t.Error("zmieniona ważność musi kończyć się odmową")
	}
}
