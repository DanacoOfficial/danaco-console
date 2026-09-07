package transport

import (
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// plikWejsciowy jest dokumentem, którym odpowiada się na ścieżki nienależące do
// żadnego pliku. Interfejs jest jedną stroną z własnym trasowaniem, więc adres
// widoku nie ma odpowiednika w pakiecie klienta.
const plikWejsciowy = "index.html"

// typyPakietu nazywa rodzaj zawartości dla rozszerzeń, których baza typów
// systemu nie zna albo zna niezgodnie z tym, czego żąda przeglądarka. Bez tego
// wykazu `.webmanifest` schodził jako `text/plain`, a przeglądarka odrzucała
// manifest — telefon nie zakładał skrótu i podawał stronę w szerokości pulpitu.
var typyPakietu = map[string]string{
	".webmanifest": "application/manifest+json",
	".json":        "application/json; charset=utf-8",
	".js":          "text/javascript; charset=utf-8",
	".mjs":         "text/javascript; charset=utf-8",
	".css":         "text/css; charset=utf-8",
	".html":        "text/html; charset=utf-8",
	".svg":         "image/svg+xml",
	".woff2":       "font/woff2",
	".png":         "image/png",
	".webp":        "image/webp",
	".ico":         "image/x-icon",
	".map":         "application/json; charset=utf-8",
	".wasm":        "application/wasm",
}

// nazwijTyp wpisuje rodzaj zawartości przed oddaniem pliku. `http.ServeFile`
// nadaje go wyłącznie wtedy, gdy nagłówka jeszcze nie ma, więc wpis stąd
// wygrywa z bazą typów systemu i z rozpoznaniem po pierwszych bajtach.
func nazwijTyp(w http.ResponseWriter, sciezka string) {
	typ, znany := typyPakietu[strings.ToLower(filepath.Ext(sciezka))]
	if !znany {
		return
	}
	w.Header().Set("Content-Type", typ)
}

// Funkcja uchwytStatyki serwuje pakiet interfejsu klienta z katalogu wskazanego jako parametr wywołania.
func uchwytStatyki(katalog string, dziennik *log.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !katalogIstnieje(katalog) {
			odmowaPakietu(w, katalog)
			return
		}
		zadany := sciezkaWKatalogu(katalog, r.URL.Path)
		if plikIstnieje(zadany) {
			nazwijTyp(w, zadany)
			http.ServeFile(w, r, zadany)
			return
		}
		indeks := filepath.Join(katalog, plikWejsciowy)
		if plikIstnieje(indeks) {
			nazwijTyp(w, indeks)
			http.ServeFile(w, r, indeks)
			return
		}
		dziennik.Printf("transport: brak pliku klienta %s", r.URL.Path)
		http.NotFound(w, r)
	})
}

// sciezkaWKatalogu zamienia ścieżkę żądania na ścieżkę w katalogu pakietu.
// Czyszczenie względem korzenia odcina wyjście poza katalog przez „..".
func sciezkaWKatalogu(katalog, sciezkaZadania string) string {
	oczyszczona := path.Clean("/" + sciezkaZadania)
	return filepath.Join(katalog, filepath.FromSlash(oczyszczona))
}

// Funkcja katalogIstnieje sprawdza, czy pakiet klienta jest fizycznie na miejscu w systemie plików dysku.
func katalogIstnieje(katalog string) bool {
	if katalog == "" {
		return false
	}
	info, err := os.Stat(katalog)
	return err == nil && info.IsDir()
}

// Funkcja plikIstnieje sprawdza, czy podana ścieżka wskazuje istniejący zwykły plik na tym dysku serwera.
func plikIstnieje(sciezka string) bool {
	info, err := os.Stat(sciezka)
	return err == nil && !info.IsDir()
}

// odmowaPakietu odpowiada, gdy pakietu klienta nie ma. Treść nazywa stan
// katalogu, bo brak plików jest stanem budowy, nie usterką rdzenia.
func odmowaPakietu(w http.ResponseWriter, katalog string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusNotFound)
	_, _ = w.Write([]byte("Danaco Console: pakiet klienta niedostępny (" + opisKatalogu(katalog) + ").\n" +
		"Serwer pracuje; kanał WebSocket jest czynny.\n"))
}

// Funkcja opisKatalogu nazywa stan katalogu klienta na potrzeby dziennika oraz treści tej odpowiedzi HTTP.
func opisKatalogu(katalog string) string {
	if katalog == "" {
		return "katalog niewskazany"
	}
	if !katalogIstnieje(katalog) {
		return "brak katalogu " + katalog
	}
	return katalog
}
