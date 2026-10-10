// Odpowiedzialność pliku: odstępstwa od heurystyki przepisywania argumentów dla programów z katalogu na danaco-nexus.
// Ścieżki bezwzględne rdzeń rozpoznaje sam; tu stoją programy, których składnia wymaga wskazówki.
package zewnetrzne

import "strings"

type specyfikacja struct {
	OpcjeWyjscia         []string
	PrzedrostkiWyjscia   []string
	OstatniWyjscie       bool
	SciezkiWzgledne      bool
	SasiedniePy          bool
	WysylajKatalog       bool
	StdinZOpcji          []string
	SciezkiWCudzyslowach bool
	KluczeJson           []string
	Przepisz             func(argumenty []string) []string
}

var specyfikacje = map[string]specyfikacja{
	"pandoc":        {OpcjeWyjscia: []string{"--output", "-o"}},
	"typst":         {OstatniWyjscie: true},
	"libreoffice":   {OpcjeWyjscia: []string{"--outdir"}, Przepisz: przepiszLibreOffice},
	"tika":          {Przepisz: przepiszTike},
	"languagetool":  {Przepisz: przepiszLanguageTool},
	"vale":          {WysylajKatalog: true},
	"pwsh":          {SciezkiWCudzyslowach: true},
	"ffmpeg":        {OstatniWyjscie: true},
	"optipng":       {OpcjeWyjscia: []string{"-out"}},
	"pngquant":      {OpcjeWyjscia: []string{"--output"}},
	"jpegoptim":     {OpcjeWyjscia: []string{"--dest"}},
	"cwebp":         {OpcjeWyjscia: []string{"-o"}},
	"7z":            {PrzedrostkiWyjscia: []string{"-o"}, SciezkiWzgledne: true},
	"realesrgan":    {OpcjeWyjscia: []string{"-o"}, Przepisz: przepiszRealesrgan},
	"piper":         {OpcjeWyjscia: []string{"-f"}, StdinZOpcji: []string{"-i", "--input-file", "--input_file"}},
	"espeak-ng":     {OpcjeWyjscia: []string{"-w"}},
	"python-wiedza": {KluczeJson: []string{"obrazy"}},
	"python-mowa":   {SasiedniePy: true},
}

func (s specyfikacja) opcjaWyjscia(opcja string) bool {
	for _, kandydat := range s.OpcjeWyjscia {
		if kandydat == opcja {
			return true
		}
	}
	return false
}

// Na nexusie Tika i LanguageTool są poleceniami z własnym archiwum, więc ścieżka klas i archiwum są zbędne.
func przepiszTike(argumenty []string) []string {
	if len(argumenty) >= 3 && argumenty[0] == "-cp" {
		return argumenty[3:]
	}
	return argumenty
}

func przepiszLanguageTool(argumenty []string) []string {
	if len(argumenty) >= 2 && argumenty[0] == "-jar" {
		return argumenty[2:]
	}
	return argumenty
}

// Profil leży w katalogu zadania na nexusie; odsyłanie go kosztowałoby dziesiątki megabajtów.
func przepiszLibreOffice(argumenty []string) []string {
	wynik := make([]string, len(argumenty))
	for i, argument := range argumenty {
		if strings.HasPrefix(argument, "-env:UserInstallation=") {
			argument = "-env:UserInstallation=file://" + znacznikWe + "/we/profil-libre"
		}
		wynik[i] = argument
	}
	return wynik
}

// Modele Real-ESRGAN stoją na nexusie przy programie, który wskazuje je sam.
func przepiszRealesrgan(argumenty []string) []string {
	wynik := make([]string, 0, len(argumenty))
	for i := 0; i < len(argumenty); i++ {
		if argumenty[i] == "-m" && i+1 < len(argumenty) {
			i++
			continue
		}
		wynik = append(wynik, argumenty[i])
	}
	return wynik
}
