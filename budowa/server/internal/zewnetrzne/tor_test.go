// Sprawdziany toru programów na atrapie serwera MCP: wejścia i wyjścia przechodzą przez katalog pośredni,
// kod i diagnostyka wracają jak przy wołaniu lokalnym, a niedostępność nexusa kończy się czytelną odmową.
package zewnetrzne

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"danacoconsole/server/internal/session"
	"danacoconsole/shared"
)

func wolajTestowo(n Narzedzie, argumenty []string, katalog string, limit time.Duration) (Wynik, error) {
	return Wolaj(context.Background(), nil, session.Okno{}, session.Zasady{}, session.Obszar{},
		n, argumenty, katalog, limit)
}

func zapiszTestowo(t *testing.T, sciezka, tresc string) {
	t.Helper()
	if err := os.WriteFile(sciezka, []byte(tresc), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestWejscieIdzieDoKataloguZadaniaAWyjscieWracaPodOryginalnaSciezke(t *testing.T) {
	s := uruchomTorPrzyAtrapie(t, "dokumenty:kopiuj-test", nil)
	s.program(t, "kopiuj-test", `cp "$1" "$2"; echo "widzialem $1 $2"`)
	katalog := t.TempDir()
	wejscie, wyjscie := filepath.Join(katalog, "we.txt"), filepath.Join(katalog, "wy.txt")
	zapiszTestowo(t, wejscie, "treść dokumentu")

	wynik, err := wolajTestowo(Narzedzie{Nazwa: "Kopiarka", Nexus: "kopiuj-test"},
		[]string{wejscie, wyjscie}, "", time.Minute)
	if err != nil {
		t.Fatalf("wołanie przez tor zakończyło się błędem: %v", err)
	}
	bajty, err := os.ReadFile(wyjscie)
	if err != nil || string(bajty) != "treść dokumentu" {
		t.Fatalf("wyjście nie wróciło pod oryginalną ścieżkę: %q, %v", bajty, err)
	}
	if !strings.Contains(string(wynik.Wyjscie), "widzialem "+wejscie+" "+wyjscie) {
		t.Fatalf("ścieżki z nexusa nie zostały zamienione z powrotem na własne: %q", wynik.Wyjscie)
	}
}

func TestProgramNaNexusieWidziSciezkiSpozaLokalnegoDysku(t *testing.T) {
	s := uruchomTorPrzyAtrapie(t, "dokumenty:sprawdz-test", nil)
	s.program(t, "sprawdz-test", `[ -f "$1" ] && grep -q "$WE" <<<"$1" && echo "wejscie-na-nexusie"`)
	wejscie := filepath.Join(t.TempDir(), "plik.txt")
	zapiszTestowo(t, wejscie, "x")

	wynik, err := wolajTestowo(Narzedzie{Nazwa: "Sprawdzian", Nexus: "sprawdz-test"}, []string{wejscie}, "", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(wynik.Wyjscie), "wejscie-na-nexusie") {
		t.Fatalf("program dostał lokalną ścieżkę zamiast ścieżki w katalogu zadania: %q", wynik.Wyjscie)
	}
}

func TestPrzedrostekWyjsciaOddajeWszystkiePowstaleStrony(t *testing.T) {
	s := uruchomTorPrzyAtrapie(t, "dokumenty:pdftoppm", nil)
	s.program(t, "pdftoppm", `echo a > "$3-1.png"; echo b > "$3-2.png"`)
	katalog := t.TempDir()
	pdf := filepath.Join(katalog, "dok.pdf")
	zapiszTestowo(t, pdf, "%PDF")

	_, err := wolajTestowo(Narzedzie{Nazwa: "poppler", Nexus: "pdftoppm"},
		[]string{"-png", pdf, filepath.Join(katalog, "strona")}, "", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	for _, nazwa := range []string{"strona-1.png", "strona-2.png"} {
		if _, err := os.Stat(filepath.Join(katalog, nazwa)); err != nil {
			t.Fatalf("strona %s nie wróciła: %v", nazwa, err)
		}
	}
}

func TestKatalogWyjsciowyZOpcjiOutdirOtrzymujeZawartosc(t *testing.T) {
	s := uruchomTorPrzyAtrapie(t, "dokumenty:libreoffice", nil)
	s.program(t, "libreoffice", `profil=; for a in "$@"; do [ "$a" = "--outdir" ] && wyj=1 && continue; [ -n "$wyj" ] && katalog=$a && wyj=; done; `+
		`for ostatni; do :; done; echo pdf > "$katalog/$(basename "${ostatni%.*}").pdf"; printf '%s\n' "$@" | grep -c "UserInstallation=file://$WE/we/profil-libre"`)
	katalog := t.TempDir()
	wynikowy := filepath.Join(katalog, "pdf")
	if err := os.MkdirAll(wynikowy, 0o755); err != nil {
		t.Fatal(err)
	}
	material := filepath.Join(katalog, "umowa.docx")
	zapiszTestowo(t, material, "docx")

	wynik, err := wolajTestowo(Narzedzie{Nazwa: "LibreOffice", Nexus: "libreoffice"}, []string{
		"-env:UserInstallation=file://" + filepath.Join(katalog, "profil-libre"), "--headless",
		"--outdir", wynikowy, material,
	}, "", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(wynik.Wyjscie)) != "1" {
		t.Fatalf("profil nie został przeniesiony do katalogu zadania: %q", wynik.Wyjscie)
	}
	if _, err := os.Stat(filepath.Join(wynikowy, "umowa.pdf")); err != nil {
		t.Fatalf("plik PDF nie wrócił do katalogu wyjściowego: %v", err)
	}
	if _, err := os.Stat(filepath.Join(katalog, "profil-libre")); err == nil {
		t.Fatal("profil nie powinien wracać z nexusa")
	}
}

func TestPrzyrostekKlatkiIPrzedrostekFormatuZostajaPrzyScieszce(t *testing.T) {
	s := uruchomTorPrzyAtrapie(t, "obraz:magick", nil)
	s.program(t, "magick", `plik=${1%%\[*}; [ -f "$plik" ] && echo "klatka:${1##*/}"; [ "$2" = "png:-" ] && printf '\x89PNG\x00\xff\xfe'`)
	obraz := filepath.Join(t.TempDir(), "gif.gif")
	zapiszTestowo(t, obraz, "GIF")

	wynik, err := wolajTestowo(Narzedzie{Nazwa: "ImageMagick", Nexus: "magick"}, []string{obraz + "[0]", "png:-"}, "", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasSuffix(wynik.Wyjscie, []byte{0x89, 'P', 'N', 'G', 0x00, 0xff, 0xfe}) {
		t.Fatalf("binarne wyjście zostało zniekształcone: %q", wynik.Wyjscie)
	}
	if !strings.Contains(string(wynik.Wyjscie), "klatka:gif.gif[0]") {
		t.Fatalf("sufiks klatki nie został zachowany przy ścieżce: %q", wynik.Wyjscie)
	}
}

func TestKodNiezerowyWracaRazemZDiagnostykaIWynikiem(t *testing.T) {
	s := uruchomTorPrzyAtrapie(t, "dokumenty:hunspell", nil)
	s.program(t, "hunspell", `echo "wynik cząstkowy"; echo "brak słownika" >&2; exit 3`)

	wynik, err := wolajTestowo(Narzedzie{Nazwa: "hunspell", Nexus: "hunspell"}, []string{"-D"}, "", time.Minute)
	if err == nil {
		t.Fatal("kod 3 powinien być błędem")
	}
	if !strings.Contains(err.Error(), "exit status 3") || !strings.Contains(err.Error(), "program powiedział: brak słownika") {
		t.Fatalf("treść błędu różni się od wołania lokalnego: %v", err)
	}
	if string(wynik.Wyjscie) != "wynik cząstkowy\n" || !strings.Contains(wynik.Diagnostyka, "brak słownika") {
		t.Fatalf("wynik razem z błędem nie niesie wyjścia i diagnostyki: %q, %q", wynik.Wyjscie, wynik.Diagnostyka)
	}
}

func TestGranicaCzasuKonczySieOdmowaZNaprawa(t *testing.T) {
	s := uruchomTorPrzyAtrapie(t, "dokumenty:wolny-test", map[string]string{zmiennaLimituAtrapy: "1"})
	s.program(t, "wolny-test", `sleep 30`)

	_, err := wolajTestowo(Narzedzie{Nazwa: "Wolny", Nexus: "wolny-test"}, nil, "", time.Second)
	if err == nil || !strings.Contains(err.Error(), "przekroczona granica czasu") || !strings.Contains(err.Error(), "naprawa:") {
		t.Fatalf("oczekiwano odmowy o przekroczeniu czasu, jest: %v", err)
	}
}

func TestNiedostepnyNexusDajeCzytelnaOdmowe(t *testing.T) {
	uruchomTorPrzyAtrapie(t, "dokumenty:kopiuj-test", map[string]string{zmiennaNiedostepnosci: "1"})

	_, err := wolajTestowo(Narzedzie{Nazwa: "Kopiarka", Nexus: "kopiuj-test"}, nil, "", time.Minute)
	var brak *BrakNarzedzia
	if !errors.As(err, &brak) {
		t.Fatalf("oczekiwano *BrakNarzedzia, jest: %v", err)
	}
	if !strings.Contains(err.Error(), "nie można połączyć się z serwerem programów (danaco-nexus)") ||
		!strings.Contains(err.Error(), "naprawa:") {
		t.Fatalf("odmowa nie nazywa nexusa i naprawy: %v", err)
	}
}

func TestBrakSerweraMcpDajeOdmoweZeZmiennaDoNaprawy(t *testing.T) {
	if err := WlaczTor(UstawieniaToru{SerwerMCP: "/nie/ma/serwera.py", Interpreter: "/nie/ma/interpretera"}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(WylaczTor)

	_, err := wolajTestowo(Narzedzie{Nazwa: "Kopiarka", Nexus: "kopiuj-test"}, nil, "", time.Minute)
	var brak *BrakNarzedzia
	if !errors.As(err, &brak) || !strings.Contains(err.Error(), ZmiennaSerwerProgramow) {
		t.Fatalf("odmowa powinna wskazywać zmienną serwera programów, jest: %v", err)
	}
}

func TestProgramPozaPrzydzialemJestOdmowaAProgramWPrzydzialeStoi(t *testing.T) {
	uruchomTorPrzyAtrapie(t, "dokumenty:pandoc,typst", nil)

	if !Stoi(Narzedzie{Program: "pandoc", Nexus: "pandoc"}) {
		t.Fatal("pandoc jest w przydziale, a Stoi mówi, że go nie ma")
	}
	if Stoi(Narzedzie{Program: "ffmpeg", Nexus: "ffmpeg"}) {
		t.Fatal("ffmpeg nie ma w przydziale, a Stoi mówi, że jest")
	}
	_, err := wolajTestowo(Narzedzie{Nazwa: "FFmpeg", Nexus: "ffmpeg"}, nil, "", time.Minute)
	var brak *BrakNarzedzia
	if !errors.As(err, &brak) || !strings.Contains(err.Error(), "nie jest dostępny w katalogu programów") {
		t.Fatalf("oczekiwano odmowy o programie spoza katalogu, jest: %v", err)
	}
}

func TestProgramBezPolaNexusZostajeNaDrodzeLokalnej(t *testing.T) {
	s := uruchomTorPrzyAtrapie(t, "dokumenty:pandoc", nil)

	if Stoi(Narzedzie{Nazwa: "Lokalny", Program: "program-ktorego-nie-ma-nigdzie"}) {
		t.Fatal("program bez pola Nexus nie może stać dzięki torowi")
	}
	_, err := wolajTestowo(Narzedzie{Nazwa: "Lokalny", Program: "program-ktorego-nie-ma-nigdzie"}, nil, "", time.Minute)
	if err == nil || !strings.Contains(err.Error(), "nie ma uruchamiacza procesów") || s.polecenia(t) != "" {
		t.Fatalf("program lokalny powinien iść dotychczasową drogą, bez serwera programów: %v", err)
	}
}

func TestOknoZdalneOmijaTor(t *testing.T) {
	s := uruchomTorPrzyAtrapie(t, "dokumenty:kopiuj-test", nil)
	s.program(t, "kopiuj-test", `true`)
	okno := session.Okno{Ustawienia: session.Ustawienia{SrodowiskoWykonania: shared.ExecutionEnvRemote}}

	_, err := Wolaj(context.Background(), nil, okno, session.Zasady{}, session.Obszar{},
		Narzedzie{Nazwa: "Kopiarka", Program: "kopiuj-test", Nexus: "kopiuj-test"}, nil, "", time.Minute)
	if err == nil || !strings.Contains(err.Error(), "nie ma uruchamiacza procesów") {
		t.Fatalf("okno zdalne powinno iść dotychczasową drogą, jest: %v", err)
	}
	if s.polecenia(t) != "" {
		t.Fatal("okno zdalne nie powinno wołać serwera programów")
	}
}

func TestArgumentyOperatoraNieTrafiajaDoPoleceniaPowloki(t *testing.T) {
	s := uruchomTorPrzyAtrapie(t, "dokumenty:echo-test", nil)
	s.program(t, "echo-test", `printf '%s|' "$@"`)

	wynik, err := wolajTestowo(Narzedzie{Nazwa: "Echo", Nexus: "echo-test"},
		[]string{"sort", "time; rm -rf /", "$(id)", "plik z 'apostrofem'"}, "", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if string(wynik.Wyjscie) != "sort|time; rm -rf /|$(id)|plik z 'apostrofem'|" {
		t.Fatalf("argumenty zostały zniekształcone: %q", wynik.Wyjscie)
	}
	polecenia := s.polecenia(t)
	for _, zakazane := range []string{"sort", "rm -rf", "$(id)", "apostrofem"} {
		if strings.Contains(polecenia, zakazane) {
			t.Fatalf("polecenie powłoki zawiera dane Operatora %q:\n%s", zakazane, polecenia)
		}
	}
}

func TestProcesSerweraPadlPoOdpowiedziIStajeNaNowo(t *testing.T) {
	s := uruchomTorPrzyAtrapie(t, "dokumenty:echo-test", map[string]string{zmiennaPadnieciaPo: "1"})
	s.program(t, "echo-test", `echo ok`)

	for numer := 1; numer <= 3; numer++ {
		time.Sleep(400 * time.Millisecond)
		wynik, err := wolajTestowo(Narzedzie{Nazwa: "Echo", Nexus: "echo-test"}, nil, "", time.Minute)
		if err != nil || strings.TrimSpace(string(wynik.Wyjscie)) != "ok" {
			t.Fatalf("wołanie %d po padzie procesu: %q, %v", numer, wynik.Wyjscie, err)
		}
	}
}

func TestWolaniaRownolegleNieMiesajaWynikow(t *testing.T) {
	s := uruchomTorPrzyAtrapie(t, "dokumenty:kopiuj-test", nil)
	s.program(t, "kopiuj-test", `sleep 0.$((RANDOM % 5)); cp "$1" "$2"`)
	katalog := t.TempDir()

	var grupa sync.WaitGroup
	for numer := 0; numer < 6; numer++ {
		grupa.Add(1)
		go func() {
			defer grupa.Done()
			nazwa := string(rune('a' + numer))
			wejscie, wyjscie := filepath.Join(katalog, nazwa+".we"), filepath.Join(katalog, nazwa+".wy")
			zapiszTestowo(t, wejscie, "treść-"+nazwa)
			if _, err := wolajTestowo(Narzedzie{Nazwa: "Kopiarka", Nexus: "kopiuj-test"},
				[]string{wejscie, wyjscie}, "", time.Minute); err != nil {
				t.Errorf("wołanie %s: %v", nazwa, err)
				return
			}
			bajty, _ := os.ReadFile(wyjscie)
			if string(bajty) != "treść-"+nazwa {
				t.Errorf("wynik %s pomieszany: %q", nazwa, bajty)
			}
		}()
	}
	grupa.Wait()
}

func TestWykazPustyTraktowanyJakoNiedostepnosc(t *testing.T) {
	uruchomTorPrzyAtrapie(t, "", map[string]string{zmiennaPustegoWykazu: "1"})

	if Stoi(Narzedzie{Program: "pandoc", Nexus: "pandoc"}) {
		t.Fatal("pusty wykaz nie może uchodzić za dostępność programu")
	}
}

func TestZasobyNexusaIstnienieISpisKatalogu(t *testing.T) {
	uruchomTorPrzyAtrapie(t, "dokumenty:kopiuj-test", nil)
	katalog := t.TempDir()
	zapiszTestowo(t, filepath.Join(katalog, "b.onnx"), "x")
	zapiszTestowo(t, filepath.Join(katalog, "a.onnx"), "x")

	istnieje, err := IstniejeNaNexusie(context.Background(), filepath.Join(katalog, "a.onnx"), filepath.Join(katalog, "brak.onnx"))
	if err != nil {
		t.Fatal(err)
	}
	if !istnieje[filepath.Join(katalog, "a.onnx")] || istnieje[filepath.Join(katalog, "brak.onnx")] {
		t.Fatalf("istnienie plików rozpoznane błędnie: %v", istnieje)
	}
	nazwy, err := PlikiNaNexusie(context.Background(), katalog)
	if err != nil || strings.Join(nazwy, ",") != "a.onnx,b.onnx" {
		t.Fatalf("spis katalogu: %v, %v", nazwy, err)
	}
}

func TestBezTorUstawieniaZeSrodowiskaNieWlaczajaNiczego(t *testing.T) {
	t.Setenv(ZmiennaSerwerProgramow, "")
	wlaczono, err := WlaczZeSrodowiska()
	if err != nil || wlaczono || TorAktywny() {
		t.Fatalf("pusta zmienna nie powinna włączać toru: %v, %v", wlaczono, err)
	}
}
