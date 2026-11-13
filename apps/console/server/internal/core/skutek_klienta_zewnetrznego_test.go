package core

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"
)

func TestAdresWewnetrznyRozpoznajeSiecLokalna(t *testing.T) {
	wewnetrzne := []string{"127.0.0.1", "10.1.2.3", "172.16.0.1", "192.168.1.1",
		"169.254.169.254", "0.0.0.0", "100.64.0.1", "::1", "fe80::1", "fc00::1", "::ffff:127.0.0.1"}
	for _, napis := range wewnetrzne {
		if !adresWewnetrzny(netip.MustParseAddr(napis)) {
			t.Errorf("%s powinien być adresem wewnętrznym", napis)
		}
	}
	for _, napis := range []string{"93.184.216.34", "8.8.8.8", "2606:4700:4700::1111"} {
		if adresWewnetrzny(netip.MustParseAddr(napis)) {
			t.Errorf("%s powinien być adresem publicznym", napis)
		}
	}
}

func TestSprawdzHostPobraniaOdrzucaLiteralyIPLocalhost(t *testing.T) {
	t.Setenv(zmiennaAdresyLokalnePobran, "")
	for _, host := range []string{"127.0.0.1", "localhost", "foo.localhost", "[::1]", "169.254.169.254", "10.0.0.5"} {
		if err := sprawdzHostPobrania(host); err == nil {
			t.Errorf("host %q został dopuszczony", host)
		}
	}
	if err := sprawdzHostPobrania("example.com"); err != nil {
		t.Errorf("host publiczny odrzucony: %v", err)
	}
}

func TestPobranieZSieciLokalnejJestZablokowane(t *testing.T) {
	t.Setenv(zmiennaAdresyLokalnePobran, "")
	wolano := false
	serwer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		wolano = true
		_, _ = w.Write([]byte("tajne"))
	}))
	defer serwer.Close()

	if _, _, err := pobierzStroneStudia(context.Background(), serwer.URL); err == nil {
		t.Error("Studio pobrało stronę z loopback")
	}
	if _, _, err := pobierzBadania(context.Background(), serwer.URL); err == nil {
		t.Error("Badania pobrały zasób z loopback")
	}
	if _, _, err := pobierzObrazSpodAdresu(context.Background(), serwer.URL, "image/png"); err == nil {
		t.Error("Design pobrał obraz z loopback")
	}
	if wolano {
		t.Fatal("serwer lokalny dostał żądanie mimo blokady")
	}
}

// Nazwa, która rozwiązuje się do loopback, przechodzi sprawdzenie literału,
// ale zatrzymuje ją kontrola w chwili łączenia.
func TestKlientZewnetrznyBlokujePoRozwiazaniuNazwy(t *testing.T) {
	t.Setenv(zmiennaAdresyLokalnePobran, "")
	serwer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		t.Error("serwer lokalny dostał żądanie")
	}))
	defer serwer.Close()

	adres := strings.Replace(serwer.URL, "127.0.0.1", "localtest.me", 1)
	zadanie, err := http.NewRequest(http.MethodGet, adres, nil)
	if err != nil {
		t.Fatal(err)
	}
	// Bez sprawdzenia literału: sprawdza się wyłącznie kontrolę połączenia.
	// Nazwa może się nie rozwiązać w środowisku bez DNS — też jest odmową.
	if _, err := klientZewnetrzny(3 * time.Second).Do(zadanie); err == nil {
		t.Fatal("połączenie z adresem lokalnym przeszło")
	}
}

func TestKlientZewnetrznyBlokujePrzekierowanieDoSieciLokalnej(t *testing.T) {
	t.Setenv(zmiennaAdresyLokalnePobran, "")
	zadanie, _ := http.NewRequest(http.MethodGet, "http://169.254.169.254/latest/meta-data", nil)
	if err := przekierowaniaZewnetrzne(zadanie, nil); err == nil {
		t.Error("przekierowanie na link-local zostało dopuszczone")
	}
	publiczne, _ := http.NewRequest(http.MethodGet, "https://example.com/", nil)
	if err := przekierowaniaZewnetrzne(publiczne, make([]*http.Request, granicaPrzekierowanPobran)); err == nil {
		t.Error("łańcuch przekierowań nie został przycięty")
	}
}

func TestNastawaOperatoraPozwalaNaAdresyLokalne(t *testing.T) {
	t.Setenv(zmiennaAdresyLokalnePobran, "1")
	serwer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte("ok"))
	}))
	defer serwer.Close()

	bajty, _, err := pobierzStroneStudia(context.Background(), serwer.URL)
	if err != nil || string(bajty) != "ok" {
		t.Fatalf("pobranie z nastawą Operatora: %q, %v", bajty, err)
	}
}

func TestZgloszenieWebhookaNaAdresLokalnyNieDajeSieZlozyc(t *testing.T) {
	t.Setenv(zmiennaAdresyLokalnePobran, "")
	zadanie, err := zadanieZewnetrzne(context.Background(), http.MethodPost, "http://127.0.0.1:1/hook",
		bytes.NewReader([]byte("{}")))
	if err == nil || zadanie != nil {
		t.Fatal("zgłoszenie na adres lokalny nie powinno dać się złożyć")
	}
}

func TestMaleASCIIZachowujeDlugosc(t *testing.T) {
	wejscie := "ȺȺȺ<SCRIPT>x</Script>Kelvin K"
	if len(maleASCII(wejscie)) != len(wejscie) {
		t.Fatal("maleASCII zmieniło długość napisu")
	}
	if got := usunElementStudia("ȺȺȺȺ<script>x</script>koniec", "script"); got != "ȺȺȺȺkoniec" {
		t.Errorf("usunElementStudia = %q", got)
	}
	if got := usunElementStudia("a<SCRIPT>x</SCRIPT>b", "script"); got != "ab" {
		t.Errorf("usunElementStudia (wielkie litery) = %q", got)
	}
	if got := wydobadzTytul("Ⱥ<TITLE>Tytuł</TITLE>"); got != "Tytuł" {
		t.Errorf("wydobadzTytul = %q", got)
	}
	if got := usunBloki("ȺȺ<style>x</style>reszta", "style"); got != "ȺȺreszta" {
		t.Errorf("usunBloki = %q", got)
	}
}

func TestWejscieTytulStronyZNaglowkiemPrzedTytulem(t *testing.T) {
	strona := "<!doctype html><html><head><meta charset=utf-8><title>Moj tytul</title></head>"
	if got := wejscieTytulStrony(strona, "zapas"); got != "Moj tytul" {
		t.Errorf("tytuł = %q", got)
	}
	if got := wejscieTytulStrony("<html></html>", "zapas"); got != "zapas" {
		t.Errorf("brak tytułu = %q", got)
	}
}

func TestCzytajZLimitemOdmawiaNadmiaru(t *testing.T) {
	if _, err := czytajZLimitem(strings.NewReader("krotko")); err != nil {
		t.Fatalf("mały strumień: %v", err)
	}
	duzy := &powtarzajacyCzytnik{zostalo: granicaSkladnikaArchiwum + 10}
	if _, err := czytajZLimitem(duzy); err == nil {
		t.Fatal("strumień ponad granicę został przyjęty")
	}
}

type powtarzajacyCzytnik struct{ zostalo int }

func (p *powtarzajacyCzytnik) Read(b []byte) (int, error) {
	if p.zostalo <= 0 {
		return 0, io.EOF
	}
	n := len(b)
	if n > p.zostalo {
		n = p.zostalo
	}
	p.zostalo -= n
	return n, nil
}

func TestBuforOgraniczonyUcinaNadmiarBezBledu(t *testing.T) {
	b := &buforOgraniczony{granica: 5}
	if n, err := b.Write([]byte("1234567")); n != 7 || err != nil {
		t.Fatalf("Write = %d, %v", n, err)
	}
	if string(b.bajty) != "12345" {
		t.Fatalf("bufor = %q", b.bajty)
	}
}

func TestCudzyslowPowerShellPodwajaApostrofy(t *testing.T) {
	if got := cudzyslowPowerShell(`C:\Users\O'Brien\x.ps1`); got != `'C:\Users\O''Brien\x.ps1'` {
		t.Errorf("cudzysłów = %s", got)
	}
}

func TestOdzyskajPanikeTlaLapiePanike(t *testing.T) {
	gotowe := make(chan struct{})
	go func() {
		defer close(gotowe)
		defer odzyskajPanikeTla("próba")
		panic("test")
	}()
	<-gotowe
}
