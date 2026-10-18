package nadajnik

import (
	"bufio"
	"net"
	"strings"
	"testing"

	"danacoconsole/server/internal/mail"
)

// serwerSMTPBezStartTLS przyjmuje jedną rozmowę, nie ogłasza STARTTLS i zapisuje, czy doszło do polecenia MAIL (a więc do nadania listu otwartym tekstem).
func serwerSMTPBezStartTLS(t *testing.T) (port int, nadano func() bool) {
	t.Helper()
	nasluch, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = nasluch.Close() })
	kanal := make(chan bool, 1)
	go func() {
		polaczenie, err := nasluch.Accept()
		if err != nil {
			kanal <- false
			return
		}
		defer polaczenie.Close()
		czytnik := bufio.NewReader(polaczenie)
		_, _ = polaczenie.Write([]byte("220 test ESMTP\r\n"))
		mail := false
		for {
			linia, err := czytnik.ReadString('\n')
			if err != nil {
				break
			}
			polecenie := strings.ToUpper(strings.TrimSpace(linia))
			switch {
			case strings.HasPrefix(polecenie, "EHLO"):
				_, _ = polaczenie.Write([]byte("250 test\r\n"))
			case strings.HasPrefix(polecenie, "MAIL"):
				mail = true
				_, _ = polaczenie.Write([]byte("250 ok\r\n"))
			case strings.HasPrefix(polecenie, "QUIT"):
				_, _ = polaczenie.Write([]byte("221 bye\r\n"))
				kanal <- mail
				return
			default:
				_, _ = polaczenie.Write([]byte("250 ok\r\n"))
			}
		}
		kanal <- mail
	}()
	return nasluch.Addr().(*net.TCPAddr).Port, func() bool { return <-kanal }
}

func wiadomoscProbna() *mail.Message {
	return &mail.Message{To: "ktos@example.com", Data: []byte("Subject: x\r\n\r\ntresc\r\n")}
}

func TestWyslijOdmawiaBezStartTLSPrzyZadanymSzyfrowaniu(t *testing.T) {
	port, nadano := serwerSMTPBezStartTLS(t)
	n := Nastawy{Host: "127.0.0.1", Port: port, Adres: "platforma@example.com", SzyfrujStartTLS: true}
	if _, err := Wyslij(n, wiadomoscProbna()); err == nil {
		t.Fatal("list nadano otwartym tekstem mimo żądanego STARTTLS")
	}
	if nadano() {
		t.Fatal("serwer dostał polecenie MAIL — doszło do downgrade'u do otwartego tekstu")
	}
}

func TestWyslijOtwartyTekstJawnieWybrany(t *testing.T) {
	port, nadano := serwerSMTPBezStartTLS(t)
	n := Nastawy{Host: "127.0.0.1", Port: port, Adres: "platforma@example.com", SzyfrujStartTLS: false}
	// Serwer atrapy nie umie DATA, więc nadanie może się nie udać dalej — liczy się, że rozmowa doszła do koperty.
	_, _ = Wyslij(n, wiadomoscProbna())
	if !nadano() {
		t.Fatal("przy jawnie wybranym otwartym tekście rozmowa powinna dojść do polecenia MAIL")
	}
}

func TestUwierzytelnienieLoginOdpowiadaNaWyzwania(t *testing.T) {
	u := &uwierzytelnienieLogin{uzytkownik: "jan", sekret: "haslo"}
	nazwa, _, _ := u.Start(nil)
	if nazwa != "LOGIN" {
		t.Fatalf("mechanizm %q", nazwa)
	}
	if odp, _ := u.Next([]byte("Username:"), true); string(odp) != "jan" {
		t.Errorf("odpowiedź na Username: %q", odp)
	}
	if odp, _ := u.Next([]byte("Password:"), true); string(odp) != "haslo" {
		t.Errorf("odpowiedź na Password: %q", odp)
	}
	if _, err := u.Next([]byte("coś innego"), true); err == nil {
		t.Error("nieznane wyzwanie powinno dać błąd")
	}
}
