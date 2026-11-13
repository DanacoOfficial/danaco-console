package mailbox

import (
	"bufio"
	"net"
	"strings"
	"testing"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
)

func TestSprawdzPoprzedniSzkic(t *testing.T) {
	if err := sprawdzPoprzedniSzkic("Drafts:12", "Drafts"); err != nil {
		t.Fatalf("szkic w folderze szkiców powinien przejść: %v", err)
	}
	if err := sprawdzPoprzedniSzkic("INBOX:123", "Drafts"); err == nil {
		t.Fatal("identyfikator z INBOX nie może być kasowany jako poprzedni szkic")
	}
	if err := sprawdzPoprzedniSzkic("bez-uid", "Drafts"); err == nil {
		t.Fatal("identyfikator bez postaci folder:UID powinien być odrzucony")
	}
}

func TestMaZnacznik(t *testing.T) {
	if !maZnacznik([]imap.Flag{imap.FlagSeen, `\draft`}, imap.FlagDraft) {
		t.Error("znacznik Draft (wielkość liter bez znaczenia) powinien być znaleziony")
	}
	if maZnacznik([]imap.Flag{imap.FlagSeen}, imap.FlagDraft) {
		t.Error("brak znacznika Draft")
	}
}

func TestJawnyTekstDozwolony(t *testing.T) {
	var n Nastawy
	for host, oczekiwane := range map[string]bool{
		"localhost": true, "127.0.0.1": true, "::1": true,
		"imap.example.com": false, "10.0.0.5": false,
	} {
		if n.jawnyTekstDozwolony(host) != oczekiwane {
			t.Errorf("host %q: oczekiwano %v", host, oczekiwane)
		}
	}
	n.DopuscJawnyTekst = true
	if !n.jawnyTekstDozwolony("imap.example.com") {
		t.Error("jawna zgoda Operatora powinna dopuszczać jawny tekst")
	}
}

// serwerBezStarttls odpowiada NO na STARTTLS, a na resztę komend OK.
func serwerBezStarttls(t *testing.T) string {
	t.Helper()
	nasluch, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Skipf("brak gniazda lokalnego: %v", err)
	}
	t.Cleanup(func() { _ = nasluch.Close() })
	go func() {
		for {
			c, err := nasluch.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				_, _ = c.Write([]byte("* OK [CAPABILITY IMAP4rev1 STARTTLS] gotowy\r\n"))
				r := bufio.NewReader(c)
				for {
					linia, err := r.ReadString('\n')
					if err != nil {
						return
					}
					pola := strings.Fields(linia)
					if len(pola) < 2 {
						continue
					}
					if strings.EqualFold(pola[1], "STARTTLS") {
						_, _ = c.Write([]byte(pola[0] + " NO STARTTLS niedostepny\r\n"))
					} else {
						_, _ = c.Write([]byte(pola[0] + " OK\r\n"))
					}
				}
			}(c)
		}
	}()
	return nasluch.Addr().String()
}

func TestPolaczJawnymGniazdem_BezZgodyOdmowaStarttlsToBlad(t *testing.T) {
	adres := serwerBezStarttls(t)
	k, err := polaczJawnymGniazdem(adres, &imapclient.Options{}, false)
	if err == nil {
		_ = k.Close()
		t.Fatal("bez zgody na jawny tekst odmowa STARTTLS musi być błędem")
	}
	// Komunikat wskazuje Operatorowi serwera zmienną, która zgodę nadaje.
	if !strings.Contains(err.Error(), ZmiennaJawnegoTekstu) {
		t.Errorf("błąd nie wskazuje zmiennej %s: %v", ZmiennaJawnegoTekstu, err)
	}
}

func TestPolaczJawnymGniazdem_ZeZgodaSchodziNaJawne(t *testing.T) {
	adres := serwerBezStarttls(t)
	k, err := polaczJawnymGniazdem(adres, &imapclient.Options{}, true)
	if err != nil {
		t.Fatalf("ze zgodą Operatora zejście na jawne gniazdo powinno się udać: %v", err)
	}
	_ = k.Close()
}
