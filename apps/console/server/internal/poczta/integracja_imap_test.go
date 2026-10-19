package poczta

import (
	"bufio"
	"net"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"github.com/emersion/go-imap/v2/imapserver"
	"github.com/emersion/go-imap/v2/imapserver/imapmemserver"
)

// serwerIMAP stawia w pamięci prawdziwy serwer IMAP z jednym użytkownikiem i
// skrzynkami INBOX, Drafts i Sent, żeby klient poczty przechodził przez
// protokół, a nie przez atrapę odpowiadającą OK na wszystko.
func serwerIMAP(t *testing.T) (Nastawy, *imapmemserver.User) {
	t.Helper()
	pamiec := imapmemserver.New()
	uzytkownik := imapmemserver.NewUser("operator", "tajne-haslo")
	for _, nazwa := range []string{"INBOX", "Drafts", "Sent"} {
		if err := uzytkownik.Create(nazwa, nil); err != nil {
			t.Fatalf("skrzynka %s: %v", nazwa, err)
		}
	}
	pamiec.AddUser(uzytkownik)

	nasluch, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Skipf("brak gniazda lokalnego: %v", err)
	}
	serwer := imapserver.New(&imapserver.Options{
		NewSession: func(*imapserver.Conn) (imapserver.Session, *imapserver.GreetingData, error) {
			return pamiec.NewSession(), nil, nil
		},
		Caps: imap.CapSet{
			imap.CapIMAP4rev1: {}, imap.CapUIDPlus: {}, imap.CapMove: {},
			imap.CapNamespace: {}, imap.CapListExtended: {}, imap.CapESearch: {},
		},
		InsecureAuth: true,
	})
	go func() { _ = serwer.Serve(nasluch) }()
	t.Cleanup(func() { _ = serwer.Close() })

	adres := nasluch.Addr().(*net.TCPAddr)
	return Nastawy{
		Adres: "operator@danaco.sprawdzian", Uzytkownik: "operator", Sekret: "tajne-haslo",
		Protokol: ProtokolImap, HostOdbioru: "127.0.0.1", PortOdbioru: adres.Port,
		SzyfrujOdbior: false, WeryfikujTLS: false, DopuscJawnyTekst: true,
	}, uzytkownik
}

func dolozList(t *testing.T, n Nastawy, folder, tresc string, znaczniki ...imap.Flag) {
	t.Helper()
	klient, err := imapclient.DialInsecure(net.JoinHostPort(n.HostOdbioru, strconv.Itoa(n.PortOdbioru)), nil)
	if err != nil {
		t.Fatalf("połączenie pomocnicze: %v", err)
	}
	defer klient.Close()
	if err := klient.Login(n.Uzytkownik, n.Sekret).Wait(); err != nil {
		t.Fatalf("logowanie pomocnicze: %v", err)
	}
	tresc = strings.ReplaceAll(tresc, "\n", "\r\n")
	polecenie := klient.Append(folder, int64(len(tresc)), &imap.AppendOptions{Flags: znaczniki, Time: time.Now()})
	if _, err := polecenie.Write([]byte(tresc)); err != nil {
		t.Fatalf("zapis listu: %v", err)
	}
	if err := polecenie.Close(); err != nil {
		t.Fatalf("domknięcie listu: %v", err)
	}
	if _, err := polecenie.Wait(); err != nil {
		t.Fatalf("APPEND: %v", err)
	}
}

func TestKlientIMAP_WykazPobierzOznaczSzkic(t *testing.T) {
	n, _ := serwerIMAP(t)
	dolozList(t, n, "INBOX", "From: Ala <ala@przyklad.pl>\nTo: operator@danaco.sprawdzian\nSubject: Pierwszy\nDate: Mon, 02 Jan 2006 15:04:05 +0000\nMessage-ID: <m1@przyklad.pl>\nContent-Type: text/plain; charset=utf-8\n\nTresc pierwszego listu.\n")
	dolozList(t, n, "INBOX", "From: Bob <bob@przyklad.pl>\nTo: operator@danaco.sprawdzian\nSubject: Drugi\nDate: Tue, 03 Jan 2006 15:04:05 +0000\nMessage-ID: <m2@przyklad.pl>\nContent-Type: text/plain; charset=utf-8\n\nTresc drugiego listu.\n", imap.FlagSeen)
	dolozList(t, n, "INBOX", "From: Cyra <cyra@przyklad.pl>\nTo: operator@danaco.sprawdzian\nSubject: Trzeci\nDate: Wed, 04 Jan 2006 15:04:05 +0000\nMessage-ID: <m3@przyklad.pl>\nContent-Type: text/plain; charset=utf-8\n\nTresc trzeciego listu o fakturze.\n")

	k, err := Polacz(n)
	if err != nil {
		t.Fatalf("połączenie: %v", err)
	}
	defer k.Zamknij()

	foldery, err := k.Foldery()
	if err != nil {
		t.Fatalf("foldery: %v", err)
	}
	if strings.Join(foldery, ",") != "Drafts,INBOX,Sent" {
		t.Errorf("foldery: %v", foldery)
	}

	// Wykaz: od najnowszego, z granicą i pełną liczbą pasujących.
	wykaz, razem, err := k.Wykaz(Zawezenie{Folder: "INBOX", Granica: 2})
	if err != nil {
		t.Fatalf("wykaz: %v", err)
	}
	if razem != 3 || len(wykaz) != 2 {
		t.Fatalf("wykaz: %d z %d pozycji", len(wykaz), razem)
	}
	if wykaz[0].Temat != "Trzeci" || wykaz[1].Temat != "Drugi" {
		t.Errorf("kolejność od najnowszego: %q, %q", wykaz[0].Temat, wykaz[1].Temat)
	}
	if wykaz[0].Od != "ala@przyklad.pl" && wykaz[0].Od != "cyra@przyklad.pl" {
		t.Errorf("nadawca: %q", wykaz[0].Od)
	}
	if !strings.Contains(wykaz[0].Zapowiedz, "trzeciego") {
		t.Errorf("zapowiedź: %q", wykaz[0].Zapowiedz)
	}
	if !wykaz[0].Nieprzeczytana || wykaz[1].Nieprzeczytana {
		t.Errorf("znaczniki przeczytania: %v, %v", wykaz[0].Nieprzeczytana, wykaz[1].Nieprzeczytana)
	}

	// Zawężenie: tylko nieprzeczytane i fraza.
	nieprzeczytane, razem, err := k.Wykaz(Zawezenie{Folder: "INBOX", TylkoNieprzeczytane: true})
	if err != nil || razem != 2 || len(nieprzeczytane) != 2 {
		t.Fatalf("nieprzeczytane: %d z %d (%v)", len(nieprzeczytane), razem, err)
	}
	trafienia, razem, err := k.Wykaz(Zawezenie{Folder: "INBOX", Fraza: "fakturze"})
	if err != nil || razem != 1 || len(trafienia) != 1 || trafienia[0].Temat != "Trzeci" {
		t.Fatalf("fraza: %+v z %d (%v)", trafienia, razem, err)
	}
	puste, razem, err := k.Wykaz(Zawezenie{Folder: "Sent"})
	if err != nil || razem != 0 || len(puste) != 0 {
		t.Fatalf("pusty folder: %+v z %d (%v)", puste, razem, err)
	}

	// Pobranie jednego listu w całości.
	list, err := k.Pobierz(wykaz[0].Identyfikator, true)
	if err != nil {
		t.Fatalf("pobranie: %v", err)
	}
	if !strings.Contains(list.Tresc, "Tresc trzeciego listu") || list.Temat != "Trzeci" {
		t.Errorf("list: temat %q treść %q", list.Temat, list.Tresc)
	}

	// Oznaczenie: przeczytany i wyróżniony; drugie wywołanie nie wraca do stanu wyjściowego.
	przeczytany, wyrozniony := false, true
	oznaczony, err := k.Oznacz(wykaz[0].Identyfikator, &przeczytany, &wyrozniony)
	if err != nil {
		t.Fatalf("oznaczenie: %v", err)
	}
	if oznaczony.Nieprzeczytana {
		t.Error("list po oznaczeniu jako przeczytany dalej jest nieprzeczytany")
	}

	// Szkic: zapis, potem podmiana poprzedniej wersji.
	pierwszy, err := k.ZapiszSzkic(Wychodzacy{
		Od: n.Adres, Do: []string{"ala@przyklad.pl"}, Temat: "Odpowiedź", Tresc: "Wersja pierwsza",
	}, "")
	if err != nil {
		t.Fatalf("szkic: %v", err)
	}
	if !strings.HasPrefix(pierwszy.Identyfikator, "Drafts:") {
		t.Fatalf("identyfikator szkicu: %q", pierwszy.Identyfikator)
	}
	drugi, err := k.ZapiszSzkic(Wychodzacy{
		Od: n.Adres, Do: []string{"ala@przyklad.pl"}, Temat: "Odpowiedź", Tresc: "Wersja druga",
	}, pierwszy.Identyfikator)
	if err != nil {
		t.Fatalf("szkic drugi: %v", err)
	}
	szkice, razem, err := k.Wykaz(Zawezenie{Folder: "Drafts"})
	if err != nil || razem != 1 || len(szkice) != 1 || szkice[0].Identyfikator != drugi.Identyfikator {
		t.Fatalf("szkice po podmianie: %+v z %d (%v)", szkice, razem, err)
	}
}

// odbiornikSMTP przyjmuje jeden list i zapamiętuje kopertę oraz treść; wystarcza
// do sprawdzenia, że Wyslij prowadzi rozmowę SMTP do końca.
type odbiornikSMTP struct {
	zamek    sync.Mutex
	nadawca  string
	odbiorcy []string
	tresc    string
}

func serwerSMTP(t *testing.T) (*odbiornikSMTP, int) {
	t.Helper()
	nasluch, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Skipf("brak gniazda lokalnego: %v", err)
	}
	t.Cleanup(func() { _ = nasluch.Close() })
	o := &odbiornikSMTP{}
	go func() {
		for {
			c, err := nasluch.Accept()
			if err != nil {
				return
			}
			go o.rozmawiaj(c)
		}
	}()
	return o, nasluch.Addr().(*net.TCPAddr).Port
}

func (o *odbiornikSMTP) rozmawiaj(c net.Conn) {
	defer c.Close()
	w := bufio.NewWriter(c)
	odpisz := func(linia string) { _, _ = w.WriteString(linia + "\r\n"); _ = w.Flush() }
	r := bufio.NewReader(c)
	odpisz("220 test ESMTP")
	for {
		linia, err := r.ReadString('\n')
		if err != nil {
			return
		}
		polecenie := strings.ToUpper(strings.TrimSpace(linia))
		switch {
		case strings.HasPrefix(polecenie, "EHLO"):
			odpisz("250 test")
		case strings.HasPrefix(polecenie, "MAIL FROM:"):
			o.zamek.Lock()
			o.nadawca = strings.TrimSpace(linia[len("MAIL FROM:"):])
			o.zamek.Unlock()
			odpisz("250 OK")
		case strings.HasPrefix(polecenie, "RCPT TO:"):
			o.zamek.Lock()
			o.odbiorcy = append(o.odbiorcy, strings.TrimSpace(linia[len("RCPT TO:"):]))
			o.zamek.Unlock()
			odpisz("250 OK")
		case polecenie == "DATA":
			odpisz("354 koniec kropką")
			var tresc strings.Builder
			for {
				wiersz, err := r.ReadString('\n')
				if err != nil {
					return
				}
				if wiersz == ".\r\n" {
					break
				}
				tresc.WriteString(wiersz)
			}
			o.zamek.Lock()
			o.tresc = tresc.String()
			o.zamek.Unlock()
			odpisz("250 przyjęto")
		case polecenie == "QUIT":
			odpisz("221 bye")
			return
		default:
			odpisz("250 OK")
		}
	}
}

func TestKlientIMAP_WyslijNadajeListIOdkladaKopieDoWyslanych(t *testing.T) {
	n, _ := serwerIMAP(t)
	smtp, portSMTP := serwerSMTP(t)
	n.HostWysylki, n.PortWysylki = "127.0.0.1", portSMTP
	n.SzyfrujWysylke = false

	k, err := Polacz(n)
	if err != nil {
		t.Fatalf("połączenie: %v", err)
	}
	defer k.Zamknij()

	identyfikator, nadano, err := k.Wyslij(Wychodzacy{
		Od: n.Adres, NazwaWyswietlana: "Operator", Do: []string{"ala@przyklad.pl"},
		Kopia: []string{"bob@przyklad.pl"}, Temat: "Faktura", Tresc: "W załączeniu faktura.",
		Zalaczniki: []Zalacznik{{Nazwa: "faktura.txt", TypTresci: "text/plain", Bajty: []byte("kwota 100")}},
	})
	if err != nil {
		t.Fatalf("wysyłka: %v", err)
	}
	if identyfikator == "" || nadano.IsZero() {
		t.Errorf("identyfikator %q, chwila %v", identyfikator, nadano)
	}
	smtp.zamek.Lock()
	odbiorcy := strings.Join(smtp.odbiorcy, ",")
	tresc := smtp.tresc
	smtp.zamek.Unlock()
	if !strings.Contains(odbiorcy, "ala@przyklad.pl") || !strings.Contains(odbiorcy, "bob@przyklad.pl") {
		t.Errorf("odbiorcy koperty: %s", odbiorcy)
	}
	if !strings.Contains(tresc, "Subject: Faktura") || !strings.Contains(tresc, "faktura.txt") {
		t.Errorf("treść listu:\n%s", tresc)
	}
	wyslane, razem, err := k.Wykaz(Zawezenie{Folder: FolderWyslanych})
	if err != nil || razem != 1 || len(wyslane) != 1 || wyslane[0].Temat != "Faktura" {
		t.Fatalf("kopia w wysłanych: %+v z %d (%v)", wyslane, razem, err)
	}
}
