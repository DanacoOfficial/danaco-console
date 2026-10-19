package core

import (
	"net"
	"strings"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"github.com/emersion/go-imap/v2/imapserver"
	"github.com/emersion/go-imap/v2/imapserver/imapmemserver"

	"danacoconsole/server/internal/transport"
	"danacoconsole/shared"
)

// Rodzina mail.* nie miała dotąd żadnego sprawdzianu przez rdzeń: podpięcie
// skrzynki (magazyn poświadczeń + wiersz), wykaz, odczyt, oznaczenie, szkic, wysyłka i odpięcie
// idą tu przez prawdziwy serwer IMAP w pamięci i odbiornik SMTP harmonii wejścia.

func serwerIMAPOperatora(t *testing.T) int {
	t.Helper()
	pamiec := imapmemserver.New()
	uzytkownik := imapmemserver.NewUser("operator", "haslo-skrzynki")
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
	return nasluch.Addr().(*net.TCPAddr).Port
}

func dolozListDoSkrzynki(t *testing.T, port int, tresc string) {
	t.Helper()
	klient, err := imapclient.DialInsecure(net.JoinHostPort("127.0.0.1", itoaPort(port)), nil)
	if err != nil {
		t.Fatalf("połączenie pomocnicze: %v", err)
	}
	defer klient.Close()
	if err := klient.Login("operator", "haslo-skrzynki").Wait(); err != nil {
		t.Fatalf("logowanie pomocnicze: %v", err)
	}
	tresc = strings.ReplaceAll(tresc, "\n", "\r\n")
	polecenie := klient.Append("INBOX", int64(len(tresc)), &imap.AppendOptions{Time: time.Now()})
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

func itoaPort(port int) string {
	znaki := []byte{}
	for port > 0 {
		znaki = append([]byte{byte('0' + port%10)}, znaki...)
		port /= 10
	}
	return string(znaki)
}

func TestPocztaOperatora_OdPodpieciaDoWysylki(t *testing.T) {
	u := zmontujDrogeWejscia(t, pocztaDziala)
	gniazdo := zPolaczeniem(u.zycie, transport.Tozsamosc{IdPolaczenia: "gniazdo-poczty"})

	u.poczta.Wyczysc()
	droga := zarejestrujWlasciciela(t, u)
	var wejscie shared.AuthVerifyResponse
	wykonajUdana(t, u.rdzen, gniazdo, shared.CommandAuthVerify, shared.AuthVerifyRequest{
		Token: droga, DeviceId: wskaznik("maszyna-poczty"),
	}, &wejscie)

	portIMAP := serwerIMAPOperatora(t)
	dolozListDoSkrzynki(t, portIMAP, "From: Ala <ala@przyklad.pl>\nTo: operator@danaco.sprawdzian\nSubject: Oferta\nDate: Mon, 02 Jan 2006 15:04:05 +0000\nMessage-ID: <o1@przyklad.pl>\nContent-Type: text/plain; charset=utf-8\n\nCzy mogę prosić o termin spotkania?\n")

	// ── podpięcie ────────────────────────────────────────────────────────────
	var dodana shared.MailAccountAddResponse
	wykonajUdana(t, u.rdzen, gniazdo, shared.CommandMailAccountAdd, shared.MailAccountAddRequest{
		Address:      "operator@danaco.sprawdzian",
		Username:     wskaznik("operator"),
		Secret:       wskaznik("haslo-skrzynki"),
		IncomingHost: wskaznik("127.0.0.1"),
		IncomingPort: &portIMAP,
		OutgoingHost: wskaznik(u.poczta.Host()),
		OutgoingPort: wskaznikLiczby(u.poczta.Port()),
		DisplayName:  wskaznik("Operator"),
	}, &dodana)
	if !dodana.Connected || dodana.Account.Id == "" {
		t.Fatalf("podpięcie: %+v", dodana)
	}

	var wykaz shared.MailAccountListResponse
	wykonajUdana(t, u.rdzen, gniazdo, shared.CommandMailAccountList, shared.MailAccountListRequest{}, &wykaz)
	if wykaz.Total != 1 || !wykaz.Accounts[0].Connected {
		t.Fatalf("wykaz skrzynek: %+v", wykaz)
	}

	// ── odczyt ───────────────────────────────────────────────────────────────
	var foldery shared.MailFolderListResponse
	wykonajUdana(t, u.rdzen, gniazdo, shared.CommandMailFolderList, shared.MailFolderListRequest{}, &foldery)
	if strings.Join(foldery.Folders, ",") != "Drafts,INBOX,Sent" {
		t.Errorf("foldery: %v", foldery.Folders)
	}
	var listy shared.MailMessageListResponse
	wykonajUdana(t, u.rdzen, gniazdo, shared.CommandMailMessageList, shared.MailMessageListRequest{}, &listy)
	if listy.Total != 1 || len(listy.Messages) != 1 || listy.Messages[0].Subject == nil ||
		*listy.Messages[0].Subject != "Oferta" {
		t.Fatalf("wykaz listów: %+v", listy)
	}
	var pobrany shared.MailMessageGetResponse
	wykonajUdana(t, u.rdzen, gniazdo, shared.CommandMailMessageGet,
		shared.MailMessageGetRequest{MessageId: listy.Messages[0].Id}, &pobrany)
	if pobrany.Message.Body == nil || !strings.Contains(*pobrany.Message.Body, "termin spotkania") {
		t.Errorf("treść listu: %+v", pobrany.Message.Body)
	}
	przeczytany := false
	var oznaczony shared.MailMessageFlagResponse
	wykonajUdana(t, u.rdzen, gniazdo, shared.CommandMailMessageFlag, shared.MailMessageFlagRequest{
		MessageId: listy.Messages[0].Id, Unread: &przeczytany,
	}, &oznaczony)
	if oznaczony.Message.Unread == nil || *oznaczony.Message.Unread {
		t.Errorf("oznaczenie nie przestawiło stanu: %+v", oznaczony.Message)
	}

	// ── szkic i wysyłka ──────────────────────────────────────────────────────
	var szkic shared.MailDraftSaveResponse
	wykonajUdana(t, u.rdzen, gniazdo, shared.CommandMailDraftSave, shared.MailDraftSaveRequest{
		To: []string{"ala@przyklad.pl"}, Subject: wskaznik("Re: Oferta"), Body: wskaznik("Proponuję wtorek."),
		InReplyTo: wskaznik("<o1@przyklad.pl>"),
	}, &szkic)
	if szkic.Draft.Id == "" {
		t.Fatalf("szkic: %+v", szkic)
	}

	u.poczta.Wyczysc()
	var wyslany shared.MailSendResponse
	wykonajUdana(t, u.rdzen, gniazdo, shared.CommandMailSend, shared.MailSendRequest{
		To: []string{"ala@przyklad.pl"}, Subject: wskaznik("Re: Oferta"), Body: wskaznik("Proponuję wtorek."),
	}, &wyslany)
	if wyslany.MessageId == "" || wyslany.SentAt == 0 {
		t.Fatalf("wysyłka: %+v", wyslany)
	}
	list := u.poczta.Ostatni(t)
	if list.Odbiorca != "ala@przyklad.pl" || !strings.Contains(rozkodowanyList(t, list), "Re: Oferta") {
		t.Errorf("list u odbiorcy: %+v", list)
	}
	if ile := liczbaWierszy(t, u, `SELECT COUNT(*) FROM list_wyslany WHERE powodzenie = 1`); ile != 1 {
		t.Errorf("ślad wysyłki: %d wierszy", ile)
	}

	// ── odpięcie: wiersz, sekret ─────────────────────────────────────────────
	var odpieta shared.MailAccountRemoveResponse
	wykonajUdana(t, u.rdzen, gniazdo, shared.CommandMailAccountRemove,
		shared.MailAccountRemoveRequest{AccountId: dodana.Account.Id}, &odpieta)
	if !odpieta.Removed {
		t.Fatal("skrzynka nie została odpięta")
	}
	wykonajUdana(t, u.rdzen, gniazdo, shared.CommandMailAccountList, shared.MailAccountListRequest{}, &wykaz)
	if wykaz.Total != 0 {
		t.Errorf("po odpięciu zostało %d skrzynek", wykaz.Total)
	}
}
