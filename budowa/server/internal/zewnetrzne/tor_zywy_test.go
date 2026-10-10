// Próba na żywo: każdy program przepięty na tor woła prawdziwy serwer programów i dostaje prawdziwe pliki,
// z argumentami w kształcie, w jakim wołają je adaptery rdzenia. Bez zmiennej DANACO_PROGRAMY_MCP próba się pomija.
package zewnetrzne

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"danacoconsole/server/internal/session"
)

const modeleNaNexusie = "/danaco-nexus/danaco-programs/modele"

type zywy struct {
	t       *testing.T
	katalog string
}

func (z zywy) sciezka(nazwa string) string { return filepath.Join(z.katalog, nazwa) }

func (z zywy) zapisz(nazwa, tresc string) string {
	z.t.Helper()
	if err := os.WriteFile(z.sciezka(nazwa), []byte(tresc), 0o644); err != nil {
		z.t.Fatal(err)
	}
	return z.sciezka(nazwa)
}

func (z zywy) wolaj(nexus string, katalog string, argumenty ...string) Wynik {
	z.t.Helper()
	poczatek := time.Now()
	wynik, err := Wolaj(context.Background(), nil, session.Okno{}, session.Zasady{}, session.Obszar{},
		Narzedzie{Nazwa: nexus, Nexus: nexus}, argumenty, katalog, 10*time.Minute)
	z.t.Logf("%s: %d ms, wyjście %d B", nexus, time.Since(poczatek).Milliseconds(), len(wynik.Wyjscie))
	if err != nil {
		z.t.Fatalf("%s: %v", nexus, err)
	}
	return wynik
}

func (z zywy) istnieje(nazwa string) {
	z.t.Helper()
	if opis, err := os.Stat(z.sciezka(nazwa)); err != nil || opis.Size() == 0 {
		z.t.Fatalf("plik %s nie wrócił z serwera programów: %v", nazwa, err)
	}
}

func (z zywy) obraz(nazwa string, szerokosc, wysokosc int) string {
	z.t.Helper()
	rysunek := image.NewRGBA(image.Rect(0, 0, szerokosc, wysokosc))
	for x := 0; x < szerokosc; x++ {
		for y := 0; y < wysokosc; y++ {
			rysunek.Set(x, y, color.RGBA{uint8(x * 255 / szerokosc), uint8(y * 255 / wysokosc), 120, 255})
		}
	}
	var bufor bytes.Buffer
	if err := png.Encode(&bufor, rysunek); err != nil {
		z.t.Fatal(err)
	}
	return z.zapisz(nazwa, bufor.String())
}

func TestTorZywyProgramyKonsoli(t *testing.T) {
	if os.Getenv(ZmiennaSerwerProgramow) == "" {
		t.Skip("próba na żywo wymaga serwera programów (zmienna " + ZmiennaSerwerProgramow + ")")
	}
	if _, err := WlaczZeSrodowiska(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(WylaczTor)
	z := zywy{t: t, katalog: t.TempDir()}

	t.Run("typst i dokumenty PDF", func(t *testing.T) {
		z.zapisz("sklad.typ", "= Protokół odbioru\nZażółć gęślą jaźń, umowa numer 2026/10.\n")
		z.wolaj("typst", "", "compile", z.sciezka("sklad.typ"), z.sciezka("sklad.pdf"))
		z.istnieje("sklad.pdf")

		tekst := z.wolaj("pdftotext", "", "-enc", "UTF-8", z.sciezka("sklad.pdf"), "-")
		if !strings.Contains(string(tekst.Wyjscie), "Protokół odbioru") {
			t.Fatalf("pdftotext: %q", tekst.Wyjscie)
		}
		z.wolaj("pdftoppm", "", "-r", "300", "-png", z.sciezka("sklad.pdf"), z.sciezka("strona"))
		z.istnieje("strona-1.png")

		rozpoznane := z.wolaj("tesseract", "", z.sciezka("strona-1.png"), "stdout", "-l", "pol")
		if !strings.Contains(strings.ToLower(string(rozpoznane.Wyjscie)), "odbioru") {
			t.Fatalf("tesseract: %q", rozpoznane.Wyjscie)
		}
		jezyki := z.wolaj("tesseract", "", "--list-langs")
		if !strings.Contains(string(jezyki.Wyjscie)+jezyki.Diagnostyka, "pol") {
			t.Fatalf("tesseract --list-langs: %q %q", jezyki.Wyjscie, jezyki.Diagnostyka)
		}
	})

	t.Run("unpaper", func(t *testing.T) {
		z.wolaj("magick", "", z.sciezka("strona-1.png"), "-colorspace", "Gray", z.sciezka("strona.pgm"))
		z.wolaj("unpaper", "", "--layout", "single", "--no-blackfilter", z.sciezka("strona.pgm"), z.sciezka("oczyszczony.pgm"))
		z.istnieje("oczyszczony.pgm")
	})

	t.Run("pandoc, libreoffice i tika", func(t *testing.T) {
		z.zapisz("umowa.md", "# Umowa najmu\n\nStrony zawierają umowę w Łodzi.\n")
		z.wolaj("pandoc", "", "--standalone", "--from", "markdown", "--to", "docx", "--output", z.sciezka("umowa.docx"), z.sciezka("umowa.md"))
		z.istnieje("umowa.docx")
		tekst := z.wolaj("pandoc", "", "--from", "docx", "--to", "plain", "--wrap", "none", "--output", "-", z.sciezka("umowa.docx"))
		if !strings.Contains(string(tekst.Wyjscie), "Umowa najmu") {
			t.Fatalf("pandoc docx → tekst: %q", tekst.Wyjscie)
		}
		z.zapisz("zloz.typ", "= Skład\ntreść\n")
		z.wolaj("pandoc", "", "--standalone", "--variable", "mainfont=DejaVu Serif", "--from", "markdown", "--to", "typst",
			"--output", z.sciezka("sklad-pandoc.typ"), z.sciezka("umowa.md"))
		z.wolaj("typst", "", "compile", z.sciezka("sklad-pandoc.typ"), z.sciezka("sklad-pandoc.pdf"))
		z.istnieje("sklad-pandoc.pdf")

		if err := os.MkdirAll(z.sciezka("pdf"), 0o755); err != nil {
			t.Fatal(err)
		}
		z.wolaj("libreoffice", "", "-env:UserInstallation=file://"+z.sciezka("profil-libre"), "--headless", "--norestore",
			"--convert-to", "pdf", "--outdir", z.sciezka("pdf"), z.sciezka("umowa.docx"))
		z.istnieje("pdf/umowa.pdf")
		if _, err := os.Stat(z.sciezka("profil-libre")); err == nil {
			t.Fatal("profil LibreOffice wrócił z serwera programów")
		}

		tika := z.wolaj("tika", "", "-cp", "", "org.apache.tika.cli.TikaCLI", "--text", "--encoding=UTF-8", z.sciezka("umowa.docx"))
		if !strings.Contains(string(tika.Wyjscie), "Umowa najmu") {
			t.Fatalf("tika: %q", tika.Wyjscie)
		}
	})

	t.Run("korekta językowa", func(t *testing.T) {
		z.zapisz("panel.md", "To jest zdanie z bledem zapisanym wyraz. Wyraz wyraz się powtarza.\n")
		lt := z.wolaj("languagetool", z.katalog, "-jar", "", "--language", "pl-PL", "--encoding", "UTF-8", "--json", z.sciezka("panel.md"))
		var odpowiedz struct {
			Matches []json.RawMessage `json:"matches"`
		}
		if err := json.Unmarshal(lt.Wyjscie, &odpowiedz); err != nil || len(odpowiedz.Matches) == 0 {
			t.Fatalf("languagetool: %v %q", err, lt.Wyjscie)
		}
		z.zapisz("pusty.txt", "")
		hs, err := Wolaj(context.Background(), nil, session.Okno{}, session.Zasady{}, session.Obszar{},
			Narzedzie{Nazwa: "hunspell", Nexus: "hunspell"}, []string{"-D", z.sciezka("pusty.txt")}, z.katalog, time.Minute)
		if !strings.Contains(hs.Diagnostyka+string(hs.Wyjscie), "pl_PL") {
			t.Fatalf("hunspell -D nie wypisał słownika polskiego (%v): %q %q", err, hs.Wyjscie, hs.Diagnostyka)
		}
		pisownia := z.wolaj("hunspell", z.katalog, "-d", "pl_PL", "-i", "UTF-8", "-a", z.sciezka("panel.md"))
		if !strings.Contains(string(pisownia.Wyjscie), "&") && !strings.Contains(string(pisownia.Wyjscie), "#") {
			t.Fatalf("hunspell nie zgłosił błędu pisowni: %q", pisownia.Wyjscie)
		}
		z.zapisz(".vale.ini", "MinAlertLevel = suggestion\n\n[*]\nBasedOnStyles = Vale\nVale.Spelling = NO\n")
		vale := z.wolaj("vale", z.katalog, "--no-exit", "--output=JSON", "panel.md")
		if !json.Valid(bytes.TrimSpace(vale.Wyjscie)) {
			t.Fatalf("vale: %q", vale.Wyjscie)
		}
	})

	t.Run("media i metadane", func(t *testing.T) {
		z.wolaj("ffmpeg", "", "-y", "-f", "lavfi", "-i", "sine=frequency=440:duration=3", z.sciezka("ton.wav"))
		z.istnieje("ton.wav")
		pomiar := z.wolaj("ffprobe", "", "-v", "quiet", "-print_format", "json", "-show_format", "-show_streams", z.sciezka("ton.wav"))
		if !strings.Contains(string(pomiar.Wyjscie), `"duration"`) {
			t.Fatalf("ffprobe: %q", pomiar.Wyjscie)
		}
		z.wolaj("ffmpeg", "", "-y", "-i", z.sciezka("ton.wav"), "-ss", "0.500", "-to", "2.000", z.sciezka("ton.ogg"))
		z.istnieje("ton.ogg")
		z.wolaj("ffmpeg", "", "-y", "-i", z.sciezka("ton.wav"), z.sciezka("ton.wav"))
		meta := z.wolaj("exiftool", "", "-json", "-n", "-g1", "-IPTC:all", "-XMP:all", "-ID3:all", z.sciezka("ton.wav"))
		if len(bytes.TrimSpace(meta.Wyjscie)) == 0 {
			t.Fatal("exiftool nie oddał JSON-a")
		}
	})

	t.Run("obraz i kompresja", func(t *testing.T) {
		z.obraz("foto.png", 640, 480)
		opis := z.wolaj("magick", "", "identify", "-format", "%m\n%w\n%h\n%[colorspace]", z.sciezka("foto.png")+"[0]")
		if !strings.HasPrefix(string(opis.Wyjscie), "PNG\n640\n480") {
			t.Fatalf("magick identify: %q", opis.Wyjscie)
		}
		przetworzony := z.wolaj("magick", z.katalog, z.sciezka("foto.png"), "-resize", "320x240", "-rotate", "90", "png:-")
		if !bytes.HasPrefix(przetworzony.Wyjscie, []byte("\x89PNG")) {
			t.Fatalf("magick png:- nie oddał PNG: %q", przetworzony.Wyjscie[:min(16, len(przetworzony.Wyjscie))])
		}
		if err := os.MkdirAll(z.sciezka("wynik"), 0o755); err != nil {
			t.Fatal(err)
		}
		z.wolaj("optipng", z.katalog, "-o2", "-quiet", "-out", z.sciezka("wynik/foto.png"), z.sciezka("foto.png"))
		z.istnieje("wynik/foto.png")
		z.wolaj("pngquant", z.katalog, "--quality=65-95", "--speed", "3", "--force", "--output", z.sciezka("wynik/foto-q.png"), z.sciezka("foto.png"))
		z.istnieje("wynik/foto-q.png")
		z.wolaj("magick", "", z.sciezka("foto.png"), "-quality", "90", z.sciezka("foto.jpg"))
		jpeg := z.wolaj("jpegoptim", z.katalog, "--strip-none", "--dest", z.sciezka("wynik"), z.sciezka("foto.jpg"))
		if _, err := os.Stat(z.sciezka("wynik/foto.jpg")); err != nil && !strings.Contains(string(jpeg.Wyjscie), "skipped") {
			t.Fatalf("jpegoptim nie oddał pliku ani nie zgłosił pominięcia: %q", jpeg.Wyjscie)
		}
		z.wolaj("cwebp", z.katalog, "-quiet", "-lossless", "-z", "9", z.sciezka("foto.png"), "-o", z.sciezka("wynik/foto.webp"))
		z.istnieje("wynik/foto.webp")
	})

	t.Run("archiwum", func(t *testing.T) {
		if err := os.MkdirAll(z.sciezka("paczka/zawartosc"), 0o755); err != nil {
			t.Fatal(err)
		}
		z.zapisz("paczka/zawartosc/a.txt", "alfa")
		z.zapisz("paczka/zawartosc/b.txt", "beta")
		z.wolaj("7z", "", "a", "-t7z", z.sciezka("paczka/wynik.7z"), z.sciezka("paczka/zawartosc")+"/*")
		z.istnieje("paczka/wynik.7z")
		z.wolaj("7z", z.sciezka("paczka"), "a", "-tzip", "-bd", "-y", "--", z.sciezka("paczka/wzgledne.zip"), "zawartosc")
		z.istnieje("paczka/wzgledne.zip")
		spis := z.wolaj("7z", z.sciezka("paczka"), "l", "-slt", "-bd", "-y", "--", z.sciezka("paczka/wzgledne.zip"))
		if !strings.Contains(string(spis.Wyjscie), "zawartosc/a.txt") {
			t.Fatalf("7z l: %q", spis.Wyjscie)
		}
		if err := os.MkdirAll(z.sciezka("rozpakowane"), 0o755); err != nil {
			t.Fatal(err)
		}
		z.wolaj("7z", z.sciezka("paczka"), "x", "-bd", "-y", "-o"+z.sciezka("rozpakowane"), "--", z.sciezka("paczka/wzgledne.zip"))
		if bajty, err := os.ReadFile(z.sciezka("rozpakowane/zawartosc/b.txt")); err != nil || string(bajty) != "beta" {
			t.Fatalf("7z x: %q %v", bajty, err)
		}
	})

	t.Run("modele obrazu", func(t *testing.T) {
		z.obraz("maly.png", 128, 96)
		z.wolaj("realesrgan", z.katalog, "-i", z.sciezka("maly.png"), "-o", z.sciezka("duzy.png"), "-s", "2",
			"-n", "realesrgan-x4plus", "-m", "/usr/local/share/realesrgan-ncnn-vulkan/models", "-f", "png")
		z.istnieje("duzy.png")
		z.wolaj("rembg", z.katalog, "i", "-m", "u2net", z.sciezka("maly.png"), z.sciezka("bez-tla.png"))
		z.istnieje("bez-tla.png")

		skrypt, err := os.ReadFile("../core/adapter_narzedzia_obraz_pomocnik_twarzy.py")
		if err != nil {
			t.Fatal(err)
		}
		z.zapisz("pomocnik_twarzy.py", string(skrypt))
		wagi := modeleNaNexusie + "/twarze"
		twarze := z.wolaj("danaco-twarze", z.katalog, z.sciezka("pomocnik_twarzy.py"), z.sciezka("maly.png"), z.sciezka("twarze.png"),
			wagi+"/GFPGANv1.4.pth", wagi)
		var odpowiedz struct {
			Ok    bool   `json:"ok"`
			Powod string `json:"powod"`
		}
		if err := json.Unmarshal(twarze.Wyjscie, &odpowiedz); err != nil {
			t.Fatalf("danaco-twarze: odpowiedź nieczytelna: %q %q", twarze.Wyjscie, twarze.Diagnostyka)
		}
		t.Logf("danaco-twarze: ok=%v powód=%q", odpowiedz.Ok, odpowiedz.Powod)
	})

	t.Run("mowa", func(t *testing.T) {
		z.zapisz("tekst.txt", "Dzień dobry, to jest próba rozpoznawania mowy w Danaco Console.")
		z.wolaj("piper", z.katalog, "-m", modeleNaNexusie+"/piper/pl_PL-gosia-medium.onnx", "-i", z.sciezka("tekst.txt"), "-f", z.sciezka("mowa-piper.wav"))
		z.istnieje("mowa-piper.wav")
		z.wolaj("espeak-ng", z.katalog, "-v", "pl", "-w", z.sciezka("mowa-espeak.wav"), "-f", z.sciezka("tekst.txt"))
		z.istnieje("mowa-espeak.wav")
		z.wolaj("espeak-ng", z.katalog, "-v", "pl", "-w", z.sciezka("odsluch.wav"), "Tekst do odsłuchu z słowem sort i time.")
		z.istnieje("odsluch.wav")

		pomocnik := "../../../pomocniki/transkrypcja"
		absPomocnik, _ := filepath.Abs(pomocnik + "/transkrypcja.py")
		gotowosc := z.wolaj("python-mowa", z.katalog, "-X", "utf8", absPomocnik, "--wersja", "--model", "small",
			"--katalog-modeli", modeleNaNexusie+"/mowa")
		t.Logf("python-mowa --wersja: %s", gotowosc.Wyjscie)
		wynik := z.wolaj("python-mowa", z.katalog, "-X", "utf8", absPomocnik, "--plik", z.sciezka("mowa-piper.wav"),
			"--model", "small", "--jezyk", "pl", "--katalog-modeli", modeleNaNexusie+"/mowa")
		t.Logf("transkrypcja: %s", wynik.Wyjscie)
		if !strings.Contains(string(wynik.Wyjscie), "Dzień dobry") {
			t.Fatalf("transkrypcja: %q %q", wynik.Wyjscie, wynik.Diagnostyka)
		}
	})

	t.Run("wiedza", func(t *testing.T) {
		wiedza, _ := filepath.Abs("../wiedza")
		wywolaj := func(skrypt string, zlecenie map[string]any) map[string]any {
			tresc, _ := json.Marshal(zlecenie)
			plik := z.zapisz("zlecenie-"+skrypt+".json", string(tresc))
			wynik := z.wolaj("python-wiedza", "", "-X", "utf8", filepath.Join(wiedza, skrypt+".py"), plik)
			var odpowiedz map[string]any
			if err := json.Unmarshal(wynik.Wyjscie, &odpowiedz); err != nil || odpowiedz["ok"] != true {
				t.Fatalf("%s: %v %q %q", skrypt, err, wynik.Wyjscie, wynik.Diagnostyka)
			}
			return odpowiedz
		}
		osadzenia := wywolaj("pomocnik_osadzen", map[string]any{
			"model": "BAAI/bge-m3", "katalogModeli": modeleNaNexusie + "/tekst/bge-m3", "wagaMb": 2200,
			"teksty": []string{"Faktury wystawiamy w ciągu siedmiu dni.", "Umowę można wypowiedzieć z miesięcznym wyprzedzeniem.", "Kot siedzi na parapecie."},
		})
		if len(osadzenia["wektory"].([]any)) != 3 || osadzenia["wymiar"].(float64) != 1024 {
			t.Fatalf("osadzenia: %v", osadzenia["wymiar"])
		}
		przesiew := wywolaj("pomocnik_przesiewu", map[string]any{
			"model": "BAAI/bge-reranker-v2-m3", "katalogModeli": modeleNaNexusie + "/tekst/bge-reranker-v2-m3", "wagaMb": 2200,
			"pytanie": "Kiedy wystawiacie faktury?", "teksty": []string{"Faktury wystawiamy w ciągu siedmiu dni.", "Kot siedzi na parapecie."},
			"oknoTokenow": 512,
		})
		oceny := przesiew["oceny"].([]any)
		if oceny[0].(float64) < 0.9 || oceny[1].(float64) > 0.1 {
			t.Fatalf("przesiew: %v", oceny)
		}
		z.wolaj("magick", "", "-size", "224x224", "xc:red", z.sciezka("czerwony.png"))
		z.wolaj("magick", "", "-size", "224x224", "xc:blue", z.sciezka("niebieski.png"))
		obraz := wywolaj("pomocnik_obrazu", map[string]any{
			"model": "openai/clip-vit-large-patch14", "katalogModeli": modeleNaNexusie + "/obraz/clip-vit-large-patch14", "wagaMb": 1600,
			"pytanie": "a red square", "obrazy": []string{z.sciezka("czerwony.png"), z.sciezka("niebieski.png"), z.sciezka("nie-ma.png")},
		})
		wyniki := obraz["oceny"].([]any)
		if wyniki[0].(float64) <= wyniki[1].(float64) {
			t.Fatalf("oś obrazu: %v", wyniki)
		}
		pominiete, _ := json.Marshal(obraz["pominiete"])
		if !strings.Contains(string(pominiete), z.sciezka("nie-ma.png")) {
			t.Fatalf("pominięty obraz nie wrócił pod ścieżką własną: %s", pominiete)
		}
	})

	t.Run("analiza skryptów", func(t *testing.T) {
		z.zapisz("skrypt.sh", "#!/bin/bash\necho $x\nif [ $y = 1 ]; then echo ok; fi\n")
		sc, err := Wolaj(context.Background(), nil, session.Okno{}, session.Zasady{}, session.Obszar{},
			Narzedzie{Nazwa: "shellcheck", Nexus: "shellcheck"}, []string{"-f", "json1", "-s", "bash", z.sciezka("skrypt.sh")}, "", time.Minute)
		if err == nil || !strings.Contains(err.Error(), "exit status 1") || !strings.Contains(string(sc.Wyjscie), "comments") {
			t.Fatalf("shellcheck powinien oddać uwagi i kod 1 jak lokalnie: %v %q", err, sc.Wyjscie)
		}
		z.wolaj("shfmt", "", "-i", "2", z.sciezka("skrypt.sh"))
		z.zapisz("skrypt.ps1", "function Get-X { param($a) $a }\n$x = 1\n")
		ps, err := Wolaj(context.Background(), nil, session.Okno{}, session.Zasady{}, session.Obszar{},
			Narzedzie{Nazwa: "pwsh", Nexus: "pwsh"}, []string{"-NoLogo", "-NoProfile", "-NonInteractive", "-Command",
				"Invoke-ScriptAnalyzer -Path '" + z.sciezka("skrypt.ps1") + "' | Select-Object Line,Column,Severity,Message,RuleName | ConvertTo-Json -Compress -AsArray"},
			"", 3*time.Minute)
		t.Logf("pwsh PSScriptAnalyzer (%v): %q %q", err, ps.Wyjscie, skrocTekst(ps.Diagnostyka, 300))
	})
}
