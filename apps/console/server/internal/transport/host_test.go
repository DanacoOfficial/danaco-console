package transport

import (
	"context"
	"io"
	"log"
	"net/http"
	"testing"
)

func serwerDoHosta(adres string, wszystkie bool, sekret string, wzorce ...string) *Serwer {
	u := Domyslne()
	u.Adres = adres
	u.WszystkieInterfejsy = wszystkie
	u.SekretNawiazania = sekret
	u.PochodzeniaDozwolone = wzorce
	u.Dziennik = log.New(io.Discard, "", 0)
	return Nowy(u)
}

func zadanieZHostem(host, origin string) *http.Request {
	r, _ := http.NewRequest(http.MethodGet, "http://"+host+"/ws", nil)
	if origin != "" {
		r.Header.Set("Origin", origin)
	}
	return r
}

func TestHostZadaniaChroniPrzedPrzepieciemDNS(t *testing.T) {
	petla := serwerDoHosta("127.0.0.1", false, "")
	przypadki := []struct {
		nazwa, host, origin string
		poswiadczone        bool
		wolno               bool
	}{
		{"adres pętli", "127.0.0.1:8080", "http://127.0.0.1:8080", false, true},
		{"localhost", "localhost:8080", "http://localhost:8080", false, true},
		{"IPv6", "[::1]:8080", "http://[::1]:8080", false, true},
		{"obca domena po przepięciu", "evil.example:8080", "http://evil.example:8080", false, false},
		{"bez Origin (nie przeglądarka)", "evil.example", "", false, true},
		{"narzędzia z poświadczeniem", "evil.example", "http://evil.example", true, true},
	}
	for _, p := range przypadki {
		if got := petla.hostZadaniaDozwolony(zadanieZHostem(p.host, p.origin), p.poswiadczone); got != p.wolno {
			t.Errorf("%s: dozwolony=%v, oczekiwano %v", p.nazwa, got, p.wolno)
		}
	}
}

func TestRozglosPrzyWymogiePomijaGniazdaPrzedBramka(t *testing.T) {
	dziennik := log.New(io.Discard, "", 0)
	swieze := nowePolaczenie(context.Background(), "a", KontoDomyslne, Tozsamosc{}, nil, 4, dziennik)
	if swieze.dopuszczoneDoRozglosu() {
		t.Error("świeże gniazdo przed bramką nie powinno odbierać rozgłoszeń")
	}
	zKontem := nowePolaczenie(context.Background(), "b", "konto-1", Tozsamosc{}, nil, 4, dziennik)
	if !zKontem.dopuszczoneDoRozglosu() {
		t.Error("gniazdo z kontem po sesji powinno odbierać rozgłoszenia")
	}
	narzedzia := nowePolaczenie(context.Background(), "c", KontoDomyslne,
		Tozsamosc{PoswiadczenieSprawdzone: true, Rodzaj: RodzajNarzedzi}, nil, 4, dziennik)
	if !narzedzia.dopuszczoneDoRozglosu() {
		t.Error("gniazdo narzędzi z poświadczeniem powinno odbierać rozgłoszenia")
	}
	przeszlo := nowePolaczenie(context.Background(), "d", KontoDomyslne, Tozsamosc{}, nil, 4, dziennik)
	przeszlo.oznaczPrzejscieBramki()
	if !przeszlo.dopuszczoneDoRozglosu() {
		t.Error("gniazdo po przejściu bramki powinno odbierać rozgłoszenia")
	}
}

func TestHostZadaniaWykazIWarunki(t *testing.T) {
	zWykazem := serwerDoHosta("127.0.0.1", false, "", "https://konsola.example.pl")
	if !zWykazem.hostZadaniaDozwolony(zadanieZHostem("konsola.example.pl", "https://konsola.example.pl"), false) {
		t.Error("domena z wykazu pochodzeń odrzucona")
	}
	if zWykazem.hostZadaniaDozwolony(zadanieZHostem("evil.example", "http://evil.example"), false) {
		t.Error("domena spoza wykazu przepuszczona")
	}
	zSekretem := serwerDoHosta("127.0.0.1", false, "tajne")
	if !zSekretem.hostZadaniaDozwolony(zadanieZHostem("evil.example", "http://evil.example"), false) {
		t.Error("przy sekrecie nawiązania sprawdzenie hosta nie obowiązuje")
	}
	publiczny := serwerDoHosta("", true, "")
	if !publiczny.hostZadaniaDozwolony(zadanieZHostem("serwer.example", "http://serwer.example"), false) {
		t.Error("nasłuch publiczny: host nie jest tu sprawdzany (chroni go bramka logowania)")
	}
}
