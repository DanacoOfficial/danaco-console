// Rozbiór argumentów toru bez serwera: które argumenty są wejściami, które wyjściami i jak odwraca się podmianę ścieżek.
package zewnetrzne

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func planTestowy(t *testing.T, nexus string, argumenty []string, katalog string) *planWywolania {
	t.Helper()
	plan, err := zbudujPlan(specyfikacje[nexus], argumenty, katalog, t.TempDir())
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	return plan
}

func zapiszPlik(t *testing.T, sciezka, tresc string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(sciezka), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(sciezka, []byte(tresc), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestSciezkaPodNexusemZostajeBezZmian(t *testing.T) {
	plan := planTestowy(t, "danaco-twarze", []string{"/danaco-nexus/danaco-programs/modele/twarze/GFPGANv1.4.pth"}, "")
	if plan.argumenty[0] != "/danaco-nexus/danaco-programs/modele/twarze/GFPGANv1.4.pth" || len(plan.wyjscia) != 0 {
		t.Fatalf("zasób nexusa nie powinien być wysyłany ani odbierany: %+v", plan)
	}
}

func TestMaskaWNazwieWysylaKatalogNadrzedny(t *testing.T) {
	katalog := t.TempDir()
	zapiszPlik(t, filepath.Join(katalog, "zawartosc", "a.txt"), "a")
	wyjscie := filepath.Join(katalog, "paczka.7z")

	plan := planTestowy(t, "7z", []string{"a", "-t7z", wyjscie, filepath.Join(katalog, "zawartosc", "*")}, "")
	if len(plan.wyjscia) != 1 || plan.wyjscia[0].oryginal != wyjscie {
		t.Fatalf("archiwum powinno być wyjściem: %+v", plan.wyjscia)
	}
	if !strings.HasSuffix(plan.argumenty[3], "/zawartosc/*") || !strings.HasPrefix(plan.argumenty[3], znacznikWe) {
		t.Fatalf("maska powinna wskazywać wystawiony katalog nadrzędny: %q", plan.argumenty[3])
	}
}

func TestPrzedrostekOWskazujeKatalogWyjsciowyA7zWzgledneIdaZKatalogu(t *testing.T) {
	katalog := t.TempDir()
	cel := filepath.Join(katalog, "tresc")
	if err := os.MkdirAll(cel, 0o755); err != nil {
		t.Fatal(err)
	}
	zapiszPlik(t, filepath.Join(katalog, "poz", "x.txt"), "x")

	plan := planTestowy(t, "7z", []string{"a", "-o" + cel, "--", "wynik.7z", "poz"}, katalog)
	if len(plan.wyjscia) != 1 || !plan.wyjscia[0].katalog || plan.wyjscia[0].oryginal != cel {
		t.Fatalf("-o powinno wskazywać katalog wyjściowy: %+v", plan.wyjscia)
	}
	if plan.cd != filepath.Join("we", "kat") || plan.argumenty[4] != "poz" {
		t.Fatalf("pozycja względna powinna zostać względna i jechać z katalogu: cd=%q %v", plan.cd, plan.argumenty)
	}
	if _, err := os.Stat(filepath.Join(plan.korzen, "we", "kat", "poz", "x.txt")); err != nil {
		t.Fatalf("pozycja względna nie została wystawiona: %v", err)
	}
}

func TestNazwaBezKatalogu7zNieJestSciezkaPoza7zIVale(t *testing.T) {
	katalog := t.TempDir()
	zapiszPlik(t, filepath.Join(katalog, "stdout"), "plik o nazwie stdout")

	plan := planTestowy(t, "tesseract", []string{"obraz.png", "stdout", "-l", "pol"}, katalog)
	if plan.cd != "" || len(plan.podmiany) != 0 {
		t.Fatalf("słowo zgodne z nazwą pliku nie powinno być wejściem: %+v", plan)
	}
}

func TestOpcjaZRownasciaNiesieSciezkeWDrugiejCzesci(t *testing.T) {
	katalog := t.TempDir()
	zapiszPlik(t, filepath.Join(katalog, "wzorzec.ini"), "ini")

	plan := planTestowy(t, "vale", []string{"--config=" + filepath.Join(katalog, "wzorzec.ini")}, "")
	if !strings.HasPrefix(plan.argumenty[0], "--config="+znacznikWe+"/we/1/") {
		t.Fatalf("wartość po „="+`" powinna być wystawiona: %q`, plan.argumenty[0])
	}
}

func TestZlecenieJsonDostajeSciezkiWzgledneAObrazyJadaZNim(t *testing.T) {
	katalog := t.TempDir()
	obraz := filepath.Join(katalog, "a.png")
	zapiszPlik(t, obraz, "png")
	zlecenie := filepath.Join(katalog, "zlecenie.json")
	tresc, _ := json.Marshal(map[string]any{"pytanie": "kot", "obrazy": []string{obraz, "/nie/ma/b.png"}})
	zapiszPlik(t, zlecenie, string(tresc))

	plan := planTestowy(t, "python-wiedza", []string{"-X", "utf8", "/danaco-nexus/skrypt.py", zlecenie}, "")
	if plan.cd == "" {
		t.Fatal("zlecenie ze ścieżkami względnymi wymaga katalogu uruchomienia")
	}
	przepisane, err := os.ReadFile(filepath.Join(plan.korzen, plan.cd, "zlecenie.json"))
	if err != nil {
		t.Fatal(err)
	}
	var wynik struct {
		Obrazy []string `json:"obrazy"`
	}
	if err := json.Unmarshal(przepisane, &wynik); err != nil {
		t.Fatal(err)
	}
	if wynik.Obrazy[0] != "pliki/0-a.png" || wynik.Obrazy[1] != "/nie/ma/b.png" {
		t.Fatalf("tylko istniejące obrazy mają zostać podmienione: %v", wynik.Obrazy)
	}
	if _, err := os.Stat(filepath.Join(plan.korzen, plan.cd, "pliki", "0-a.png")); err != nil {
		t.Fatalf("obraz nie został wystawiony: %v", err)
	}
	odpowiedz := plan.odwroc([]byte(`{"pominiete":[{"obraz":"pliki/0-a.png"}]}`), "/n/we", "/n/wy")
	if !strings.Contains(string(odpowiedz), `"obraz":"`+obraz+`"`) {
		t.Fatalf("nazwa względna w odpowiedzi nie wróciła do ścieżki własnej: %s", odpowiedz)
	}
}

func TestSkryptPythonaJedzieZRodzenstwem(t *testing.T) {
	katalog := t.TempDir()
	zapiszPlik(t, filepath.Join(katalog, "transkrypcja.py"), "import silnik")
	zapiszPlik(t, filepath.Join(katalog, "silnik.py"), "x = 1")
	zapiszPlik(t, filepath.Join(katalog, "notatki.txt"), "nie")

	plan := planTestowy(t, "python-mowa", []string{"-X", "utf8", filepath.Join(katalog, "transkrypcja.py")}, "")
	numer := strings.Split(strings.TrimPrefix(plan.argumenty[2], znacznikWe+"/we/"), "/")[0]
	if _, err := os.Stat(filepath.Join(plan.korzen, "we", numer, "silnik.py")); err != nil {
		t.Fatalf("rodzeństwo .py powinno jechać ze skryptem: %v", err)
	}
	if _, err := os.Stat(filepath.Join(plan.korzen, "we", numer, "notatki.txt")); err == nil {
		t.Fatal("pliki inne niż .py nie powinny jechać")
	}
}

func TestPrzepisaniaTikiLanguageToolaILibreOffice(t *testing.T) {
	tika := przepiszTike([]string{"-cp", "x.jar:lib/*", "org.apache.tika.cli.TikaCLI", "--text", "plik"})
	if strings.Join(tika, " ") != "--text plik" {
		t.Fatalf("Tika: %v", tika)
	}
	jezyk := przepiszLanguageTool([]string{"-jar", "lt.jar", "--language", "pl", "plik"})
	if strings.Join(jezyk, " ") != "--language pl plik" {
		t.Fatalf("LanguageTool: %v", jezyk)
	}
	biuro := przepiszLibreOffice([]string{"-env:UserInstallation=file:///tmp/p", "--headless"})
	if biuro[0] != "-env:UserInstallation=file://"+znacznikWe+"/we/profil-libre" || biuro[1] != "--headless" {
		t.Fatalf("LibreOffice: %v", biuro)
	}
	powiekszenie := przepiszRealesrgan([]string{"-i", "a", "-m", "/usr/local/share/modele", "-f", "png"})
	if strings.Join(powiekszenie, " ") != "-i a -f png" {
		t.Fatalf("Real-ESRGAN: %v", powiekszenie)
	}
}

func TestOdwrocenieZamieniaSciezkiWejscIWyjsc(t *testing.T) {
	katalog := t.TempDir()
	wejscie := filepath.Join(katalog, "we.txt")
	zapiszPlik(t, wejscie, "x")
	wyjscie := filepath.Join(katalog, "wy.txt")

	plan := planTestowy(t, "pandoc", []string{"--output", wyjscie, wejscie}, "")
	tekst := "błąd w /n/we/we/1/we.txt oraz /n/wy/o0/wy.txt"
	odwrocony := string(plan.odwroc([]byte(tekst), "/n/we", "/n/wy"))
	if odwrocony != "błąd w "+wejscie+" oraz "+wyjscie {
		t.Fatalf("odwrócenie ścieżek: %q", odwrocony)
	}
}

func TestSzablonPoleceniaNieNiesieDanychOperatora(t *testing.T) {
	szablon := szablonProgramu("magick", 2, "we/kat", false)
	for _, oczekiwane := range []string{`"$WY/o0" "$WY/o1"`, `cd "$WE/we/kat"`, `magick "${A[@]}"`, "exit $?"} {
		if !strings.Contains(szablon, oczekiwane) {
			t.Errorf("w szablonie brakuje %q:\n%s", oczekiwane, szablon)
		}
	}
}

func TestSciezkaWApostrofachPolecenia(t *testing.T) {
	skrypt := filepath.Join(t.TempDir(), "s.ps1")
	zapiszPlik(t, skrypt, "Write-Host 1")

	plan := planTestowy(t, "pwsh", []string{"-NoProfile", "-Command", "Invoke-ScriptAnalyzer -Path '" + skrypt + "' | Out-Null"}, "")
	if !strings.Contains(plan.argumenty[2], "-Path '"+znacznikWe+"/we/1/s.ps1' |") {
		t.Fatalf("ścieżka w apostrofach powinna wskazywać wystawiony plik: %q", plan.argumenty[2])
	}
}

func TestKatalogWolaniaValeJedzieCalyIZNiegoStartuje(t *testing.T) {
	katalog := t.TempDir()
	zapiszPlik(t, filepath.Join(katalog, ".vale.ini"), "MinAlertLevel = suggestion")
	zapiszPlik(t, filepath.Join(katalog, "panel.md"), "tekst")

	plan := planTestowy(t, "vale", []string{"--no-exit", "--output=JSON", "panel.md"}, katalog)
	if plan.cd != filepath.Join("we", "kat") || plan.argumenty[2] != "panel.md" {
		t.Fatalf("vale ma startować w katalogu wołania: cd=%q %v", plan.cd, plan.argumenty)
	}
	if _, err := os.Stat(filepath.Join(plan.korzen, "we", "kat", ".vale.ini")); err != nil {
		t.Fatalf("konfiguracja Vale powinna jechać z katalogiem: %v", err)
	}
}

func TestPlikTekstuZOpcjiIJestStdinemProgramu(t *testing.T) {
	katalog := t.TempDir()
	tekst := filepath.Join(katalog, "tekst.txt")
	zapiszPlik(t, tekst, "Dzień dobry")

	plan := planTestowy(t, "piper", []string{"-m", "/danaco-nexus/modele/gosia.onnx", "-i", tekst, "-f", filepath.Join(katalog, "mowa.wav")}, "")
	if !plan.stdin || !strings.HasPrefix(plan.argumenty[0], znacznikWe+"/we/") {
		t.Fatalf("plik z opcji -i powinien jechać jako pierwszy argument i stdin: %+v", plan.argumenty)
	}
	for _, argument := range plan.argumenty[1:] {
		if argument == "-i" || strings.HasSuffix(argument, "tekst.txt") {
			t.Fatalf("opcja -i i jej wartość nie mogą zostać w argumentach programu: %v", plan.argumenty)
		}
	}
	if szablon := szablonProgramu("piper", 1, "", true); !strings.Contains(szablon, `piper "${A[@]:1}" < "${A[0]}"`) {
		t.Fatalf("szablon nie przekierowuje stdin: %s", szablon)
	}
}
