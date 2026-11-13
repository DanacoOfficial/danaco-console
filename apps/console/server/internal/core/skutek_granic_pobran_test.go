package core

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"net/http"
	"net/http/httptest"
)

// Pobranie ponad granicę kończy się błędem, nie cichym ucięciem (A-N09).
func TestPobraniaPonadGranicaOdmawiajaZamiastObcinac(t *testing.T) {
	t.Setenv(zmiennaAdresyLokalnePobran, "1")
	duzo := strings.Repeat("a", granicaTresciStrony+1)
	serwer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write([]byte(duzo))
	}))
	defer serwer.Close()

	if _, _, err := pobierzStroneStudia(context.Background(), serwer.URL); err == nil {
		t.Error("Studio przyjęło stronę ponad granicą")
	}
	if granicaTresciBadania <= granicaTresciStrony {
		if _, _, err := pobierzBadania(context.Background(), serwer.URL); err == nil {
			t.Error("Badania przyjęły odpowiedź ponad granicą")
		}
	}
	if limitPobraniaObrazu <= granicaTresciStrony {
		if _, _, err := pobierzObrazSpodAdresu(context.Background(), serwer.URL, "image/png"); err == nil {
			t.Error("Design przyjął obraz ponad granicą")
		}
	}
}

func TestPobranieWGranicyDziala(t *testing.T) {
	t.Setenv(zmiennaAdresyLokalnePobran, "1")
	serwer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("<html>ok</html>"))
	}))
	defer serwer.Close()
	bajty, _, err := pobierzStroneStudia(context.Background(), serwer.URL)
	if err != nil || string(bajty) != "<html>ok</html>" {
		t.Errorf("pobranie w granicy: %q, %v", bajty, err)
	}
}

func TestCzytajDoKoncaObcinaZaznaczajacIOdczytujeReszte(t *testing.T) {
	wejscie := strings.NewReader(strings.Repeat("x", granicaWyjsciaGita+10))
	wynik := czytajDoKonca(wejscie)
	if !strings.Contains(wynik, "obcięte") {
		t.Error("obcięcie nie zostało zaznaczone w treści")
	}
	if wejscie.Len() != 0 {
		t.Error("reszta strumienia nie została wyczytana (proces zawisłby na potoku)")
	}
	if got := czytajDoKonca(strings.NewReader("krótko")); got != "krótko" {
		t.Errorf("krótkie wyjście = %q", got)
	}
}

func TestSciezkaWzgledemKataloguOdmawiaPrzezDowiazanie(t *testing.T) {
	katalog := t.TempDir()
	poza := t.TempDir()
	if err := os.WriteFile(filepath.Join(poza, "a.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(poza, filepath.Join(katalog, "ln")); err != nil {
		t.Skipf("dowiązania niedostępne: %v", err)
	}
	if _, err := sciezkaWzgledemKatalogu(katalog, "ln/a.txt"); err == nil {
		t.Error("ścieżka przez dowiązanie poza katalog została przyjęta")
	}
	if err := os.WriteFile(filepath.Join(katalog, "b.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := sciezkaWzgledemKatalogu(katalog, "b.txt"); err != nil {
		t.Errorf("zwykła ścieżka odrzucona: %v", err)
	}
}

func TestAdresPosrednikaRozpoznajeAdresZeZmiennych(t *testing.T) {
	t.Setenv("HTTPS_PROXY", "")
	t.Setenv("https_proxy", "")
	t.Setenv("HTTP_PROXY", "http://10.1.2.3:3128")
	if !adresPosrednika("10.1.2.3:3128") {
		t.Error("adres pośrednika nie został rozpoznany")
	}
	if adresPosrednika("10.1.2.3:80") || adresPosrednika("127.0.0.1:3128") {
		t.Error("obcy adres uznany za pośrednika")
	}
}

func TestKontrolaPolaczeniaNadalBlokujeAdresWewnetrzny(t *testing.T) {
	t.Setenv(zmiennaAdresyLokalnePobran, "")
	t.Setenv("HTTP_PROXY", "")
	t.Setenv("http_proxy", "")
	t.Setenv("HTTPS_PROXY", "")
	t.Setenv("https_proxy", "")
	if err := kontrolaPolaczenia("tcp", "127.0.0.1:80", nil); err == nil {
		t.Error("loopback przeszedł kontrolę połączenia")
	}
}
