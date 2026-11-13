// Odpowiedzialność pliku: magazyn poświadczeń, zbiór sekretów bytów rdzenia trzymany poza bazą produktu, w osobnym pliku katalogu danych.
package dane

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"danacoconsole/server/internal/envvars"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

// nazwaPlikuMagazynuPoswiadczen to plik sekretów w katalogu danych rdzenia, zapisywany z prawami tylko dla właściciela.
const nazwaPlikuMagazynuPoswiadczen = "poswiadczenia.sejf"

// przedrostekOdwolania znakuje odwołanie oddawane bazie, żeby było widać, że
// wskazuje wpis magazynu poświadczeń, a nie zmienną środowiskową ani ścieżkę profilu.
const przedrostekOdwolania = "sejf:"

// zmiennaKlucza wskazuje plik klucza szyfrowania, pieczętującego magazyn poświadczeń. Na serwerze wdrożenia
// klucz leży poza katalogiem danych: kopia bazy ani kopia katalogu danych nie
// wystarczą do odczytania haseł IMAP/SMTP i kluczy API.
const zmiennaKlucza = "DANACO_ENCRYPTION_KEY"

// nazwaPlikuKlucza to klucz własny rdzenia, zakładany w katalogu danych przy
// pierwszym użyciu magazynu poświadczeń, gdy zmienna nie wskazuje klucza. Instalacja na
// urządzeniu Operatora nie ma skąd wziąć zmiennej, a bez klucza nie da się
// założyć pierwszego konta (rozstrzygnięcie 26 w docs/management/decyzje.md).
const nazwaPlikuKlucza = "sejf.klucz"

// prawaKlucza to jedyne prawa dopuszczane dla pliku klucza — odczyt wyłącznie
// dla właściciela procesu rdzenia, bez prawa zapisu. Na Windows bity praw nie
// niosą tej treści (system zwraca 0444 albo 0666 wedle atrybutu „tylko do
// odczytu”), dlatego tam sprawdzenie nie obowiązuje.
const prawaKlucza = 0o400

// dlugoscKlucza wymusza AES-256: klucz krótszy zmieniałby siłę pieczęci bez śladu.
const dlugoscKlucza = 32

// znacznikPostaci otwiera plik zapieczętowany. Plik bez tego znacznika pochodzi
// sprzed pieczętowania i jest czytany jako czysty JSON — pierwszy zapis pieczętuje go.
const znacznikPostaci = "danaco-sejf-aes256gcm-v1\n"

// MagazynPoswiadczenPlikowy jest magazynem poświadczeń opartym o plik katalogu danych. Spełnia
// port core.MagazynPoswiadczen strukturalnie (metody Zapisz/Usun) — pakiet dane
// nie importuje pakietu core.
type MagazynPoswiadczenPlikowy struct {
	sciezka string
}

// zamekMagazynowPoswiadczen jest wspólny dla wszystkich instancji: rdzeń składa kilka
// magazynów poświadczeń nad jednym plikiem (konta, rozszerzenia, aplikacje), a
// odczyt-zmiana-zapis chroniony zamkiem pojedynczej instancji gubił wpisy sąsiedniej
// i zderzał się z nią na wspólnej nazwie pliku tymczasowego.
var zamekMagazynowPoswiadczen sync.Mutex

// NowyMagazynPoswiadczenPlikowy składa magazyn poświadczeń nad plikiem w podanym katalogu danych. Katalog nie
// musi jeszcze istnieć — powstanie przy pierwszym zapisie.
func NowyMagazynPoswiadczenPlikowy(katalogDanych string) *MagazynPoswiadczenPlikowy {
	return &MagazynPoswiadczenPlikowy{sciezka: filepath.Join(katalogDanych, nazwaPlikuMagazynuPoswiadczen)}
}

// Zapisz umieszcza poświadczenie bytu w magazynie poświadczeń i zwraca odwołanie do niego.
// Odwołanie jest stabilne dla bytu — ponowny zapis tego samego bytu nadpisuje
// sekret i oddaje to samo odwołanie. Bez klucza zapis kończy się odmową; sekret
// nie ląduje na dysku otwartym tekstem nawet wtedy, gdy odmowa zatrzyma czynność
// Operatora.
func (s *MagazynPoswiadczenPlikowy) Zapisz(_ context.Context, byt, poswiadczenie string) (string, error) {
	byt = strings.TrimSpace(byt)
	if byt == "" {
		return "", fmt.Errorf("dane: sejf: zapis bez wskazania bytu")
	}
	zamekMagazynowPoswiadczen.Lock()
	defer zamekMagazynowPoswiadczen.Unlock()
	wpisy, err := s.wczytaj()
	if err != nil {
		return "", err
	}
	wpisy[byt] = poswiadczenie
	if err := s.zapisz(wpisy); err != nil {
		return "", err
	}
	return przedrostekOdwolania + byt, nil
}

// Odczytaj zwraca poświadczenie bytu i znacznik, czy wpis w magazynie poświadczeń istnieje; brak pliku i brak wpisu dają ten sam wynik bez błędu.
func (s *MagazynPoswiadczenPlikowy) Odczytaj(_ context.Context, byt string) (string, bool) {
	byt = strings.TrimSpace(byt)
	if byt == "" {
		return "", false
	}
	zamekMagazynowPoswiadczen.Lock()
	defer zamekMagazynowPoswiadczen.Unlock()
	wpisy, err := s.wczytaj()
	if err != nil {
		// Port zwraca tylko (wartość, jest) — przyczynę (zły klucz, złe prawa
		// pliku) trzeba zostawić w dzienniku, inaczej wygląda jak brak wpisu.
		log.Printf("dane: sejf: odczyt bytu %q nieudany: %v", byt, err)
		return "", false
	}
	poswiadczenie, jest := wpisy[byt]
	return poswiadczenie, jest
}

// Usun kasuje poświadczenie bytu z magazynu poświadczeń wraz z jego odwołaniem w bazie danych; brak wpisu nie jest błędem.
func (s *MagazynPoswiadczenPlikowy) Usun(_ context.Context, byt string) error {
	byt = strings.TrimSpace(byt)
	if byt == "" {
		return nil
	}
	zamekMagazynowPoswiadczen.Lock()
	defer zamekMagazynowPoswiadczen.Unlock()
	wpisy, err := s.wczytaj()
	if err != nil {
		return err
	}
	if _, jest := wpisy[byt]; !jest {
		return nil
	}
	delete(wpisy, byt)
	return s.zapisz(wpisy)
}

// wczytaj odczytuje mapę sekretów z pliku. Brak pliku znaczy pusty magazyn poświadczeń, nie
// błąd — pierwszy zapis dopiero go założy. Plik zapieczętowany wymaga klucza;
// plik bez znacznika postaci pochodzi sprzed pieczętowania i idzie jako czysty
// JSON, bo odmowa odczytu nie usunęłaby go z dysku, a odcięłaby dostęp do
// poświadczeń już zapisanych. Wołane pod zamkiem.
func (s *MagazynPoswiadczenPlikowy) wczytaj() (map[string]string, error) {
	surowe, err := os.ReadFile(s.sciezka)
	if os.IsNotExist(err) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("dane: sejf: odczyt %s: %w", s.sciezka, err)
	}
	wpisy := map[string]string{}
	if len(bytes.TrimSpace(surowe)) == 0 {
		return wpisy, nil
	}
	if bytes.HasPrefix(surowe, []byte(znacznikPostaci)) {
		klucz, err := s.wczytajKlucz()
		if err != nil {
			return nil, err
		}
		surowe, err = odpieczetuj(klucz, surowe)
		if err != nil {
			return nil, fmt.Errorf("dane: sejf: %s nie otwiera się tym kluczem: %w", s.sciezka, err)
		}
	}
	if err := json.Unmarshal(surowe, &wpisy); err != nil {
		return nil, fmt.Errorf("dane: sejf: treść %s nieczytelna: %w", s.sciezka, err)
	}
	return wpisy, nil
}

// zapisz utrwala mapę sekretów zapieczętowaną kluczem spoza bazy, z prawami
// tylko dla właściciela. Zapis idzie przez plik tymczasowy i przemianowanie, żeby
// awaria w połowie nie zostawiła pliku obciętego. Wołane pod zamkiem.
func (s *MagazynPoswiadczenPlikowy) zapisz(wpisy map[string]string) error {
	if err := os.MkdirAll(filepath.Dir(s.sciezka), 0o700); err != nil {
		return fmt.Errorf("dane: sejf: katalog %s: %w", filepath.Dir(s.sciezka), err)
	}
	klucz, err := s.wczytajKlucz()
	if err != nil {
		return err
	}
	jawne, err := json.Marshal(wpisy)
	if err != nil {
		return fmt.Errorf("dane: sejf: kodowanie: %w", err)
	}
	zapieczetowane, err := zapieczetuj(klucz, jawne)
	if err != nil {
		return err
	}
	if err := zapiszAtomowo(s.sciezka, zapieczetowane, 0o600, false); err != nil {
		return fmt.Errorf("dane: sejf: zapis %s: %w", s.sciezka, err)
	}
	return nil
}

// wczytajKlucz podaje klucz pieczęci: ze zmiennej środowiska, a bez niej z pliku
// klucza własnego w katalogu danych, założonego przy pierwszym użyciu. Prawa
// szersze niż odczyt właściciela i zła długość kończą się odmową nazwaną —
// sekret nie ma innej drogi na dysk niż przez ten klucz.
func (s *MagazynPoswiadczenPlikowy) wczytajKlucz() ([]byte, error) {
	sciezka := strings.TrimSpace(envvars.Getenv(zmiennaKlucza))
	wlasny := sciezka == ""
	if wlasny {
		sciezka = s.sciezkaKluczaWlasnego()
		if err := zalozKluczWlasny(sciezka); err != nil {
			return nil, err
		}
	}
	stan, err := os.Stat(sciezka)
	if err != nil {
		return nil, fmt.Errorf("dane: sejf: klucz %s niedostępny: %w", sciezka, err)
	}
	if stan.IsDir() {
		return nil, fmt.Errorf("dane: sejf: klucz %s jest katalogiem, nie plikiem", sciezka)
	}
	if runtime.GOOS != "windows" && stan.Mode().Perm() != prawaKlucza {
		return nil, fmt.Errorf("dane: sejf: klucz %s ma prawa %04o, wymagane %04o",
			sciezka, stan.Mode().Perm(), prawaKlucza)
	}
	tresc, err := os.ReadFile(sciezka)
	if err != nil {
		return nil, fmt.Errorf("dane: sejf: odczyt klucza %s: %w", sciezka, err)
	}
	if wlasny {
		klucz, zapieczetowany, err := odbezpieczKluczWlasny(tresc)
		if err != nil {
			return nil, fmt.Errorf("dane: sejf: klucz %s: %w", sciezka, err)
		}
		if zapieczetowany {
			return klucz, nil
		}
	}
	return rozbierzKlucz(sciezka, tresc)
}

// sciezkaKluczaWlasnego wskazuje klucz zakładany przez rdzeń obok pliku magazynu poświadczeń.
func (s *MagazynPoswiadczenPlikowy) sciezkaKluczaWlasnego() string {
	return filepath.Join(filepath.Dir(s.sciezka), nazwaPlikuKlucza)
}

// zalozKluczWlasny losuje klucz i zapisuje go szesnastkowo z prawami tylko do
// odczytu dla właściciela. Plik istniejący zostaje nietknięty: nadpisanie
// odcięłoby dostęp do wszystkiego, co magazyn poświadczeń już zapieczętował.
func zalozKluczWlasny(sciezka string) error {
	if _, err := os.Stat(sciezka); err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("dane: sejf: klucz %s: %w", sciezka, err)
	}
	surowy := make([]byte, dlugoscKlucza)
	if _, err := io.ReadFull(rand.Reader, surowy); err != nil {
		return fmt.Errorf("dane: sejf: nie można wylosować klucza: %w", err)
	}
	zapis, err := zabezpieczKluczWlasny(surowy)
	if err != nil {
		return err
	}
	// Klucz kładzie się bez nadpisania: drugi proces, który założył klucz
	// wcześniej, wygrywa, a ten zostaje nietknięty.
	if err := zapiszAtomowo(sciezka, zapis, prawaKlucza, true); err != nil {
		return fmt.Errorf("dane: sejf: zapis klucza %s: %w", sciezka, err)
	}
	return nil
}

// zapiszAtomowo zapisuje plik przez tymczasowy o nazwie jednorazowej (O_EXCL,
// z numerem procesu), z fsync pliku i katalogu. Pozostałość po przerwanym
// zapisie (plik tymczasowy o prawach 0400) nie blokuje kolejnej próby, a
// każda porażka sprząta po sobie. bezNadpisania zostawia plik docelowy
// nietknięty, gdy już istnieje (twarde dowiązanie jest atomowe).
func zapiszAtomowo(sciezka string, tresc []byte, prawa os.FileMode, bezNadpisania bool) (blad error) {
	tymczasowy := fmt.Sprintf("%s.%d.tmp", sciezka, os.Getpid())
	_ = os.Remove(tymczasowy) // pozostałość po przerwanym zapisie tego samego procesu
	plik, err := os.OpenFile(tymczasowy, os.O_WRONLY|os.O_CREATE|os.O_EXCL, prawa)
	if err != nil {
		return err
	}
	defer func() {
		if blad != nil {
			_ = os.Remove(tymczasowy)
		}
	}()
	if _, err := plik.Write(tresc); err != nil {
		_ = plik.Close()
		return err
	}
	if err := plik.Sync(); err != nil {
		_ = plik.Close()
		return err
	}
	if err := plik.Close(); err != nil {
		return err
	}
	if bezNadpisania {
		err := os.Link(tymczasowy, sciezka)
		_ = os.Remove(tymczasowy)
		if err != nil && !os.IsExist(err) {
			return err
		}
	} else if err := os.Rename(tymczasowy, sciezka); err != nil {
		return err
	}
	if katalog, err := os.Open(filepath.Dir(sciezka)); err == nil {
		_ = katalog.Sync() // fsync katalogu bywa nieobsługiwany (Windows) — wtedy pomijany
		_ = katalog.Close()
	}
	return nil
}

// OpisKlucza mówi do dziennika startu, skąd magazyn poświadczeń bierze klucz. Nie czyta ani
// nie zakłada klucza — to robi pierwsze użycie magazynu poświadczeń.
func (s *MagazynPoswiadczenPlikowy) OpisKlucza() string {
	if sciezka := strings.TrimSpace(envvars.Getenv(zmiennaKlucza)); sciezka != "" {
		return "klucz ze zmiennej " + zmiennaKlucza + ": " + sciezka
	}
	return "klucz własny rdzenia: " + s.sciezkaKluczaWlasnego()
}

// rozbierzKlucz przyjmuje klucz zapisany szesnastkowo albo trzydziestoma dwoma
// bajtami wprost. Skracania ani rozciągania tu nie ma: klucz o innej długości
// zmieniałby siłę pieczęci bez śladu w pliku.
func rozbierzKlucz(sciezka string, tresc []byte) ([]byte, error) {
	oczyszczona := bytes.TrimSpace(tresc)
	if len(oczyszczona) == 2*dlugoscKlucza {
		klucz, err := hex.DecodeString(string(oczyszczona))
		if err != nil {
			return nil, fmt.Errorf("dane: sejf: klucz %s nie jest zapisem szesnastkowym: %w", sciezka, err)
		}
		return klucz, nil
	}
	if len(oczyszczona) == dlugoscKlucza {
		return oczyszczona, nil
	}
	return nil, fmt.Errorf("dane: sejf: klucz %s ma %d bajtów — wymagane %d bajtów albo %d znaków szesnastkowych",
		sciezka, len(oczyszczona), dlugoscKlucza, 2*dlugoscKlucza)
}

// zapieczetuj składa plik magazynu poświadczeń: znacznik postaci, a po nim jednorazowa wartość
// i szyfrogram AES-256-GCM zapisane base64. Jednorazowa wartość idzie przed
// szyfrogramem, żeby odczyt nie potrzebował niczego poza samym plikiem i kluczem.
func zapieczetuj(klucz, jawne []byte) ([]byte, error) {
	pieczec, err := pieczecGCM(klucz)
	if err != nil {
		return nil, err
	}
	jednorazowa := make([]byte, pieczec.NonceSize())
	if _, err := io.ReadFull(rand.Reader, jednorazowa); err != nil {
		return nil, fmt.Errorf("dane: sejf: nie można wylosować wartości jednorazowej: %w", err)
	}
	szyfrogram := pieczec.Seal(jednorazowa, jednorazowa, jawne, nil)
	plik := make([]byte, 0, len(znacznikPostaci)+base64.StdEncoding.EncodedLen(len(szyfrogram))+1)
	plik = append(plik, znacznikPostaci...)
	plik = append(plik, base64.StdEncoding.EncodeToString(szyfrogram)...)
	plik = append(plik, '\n')
	return plik, nil
}

// odpieczetuj odczytuje plik złożony przez zapieczetuj. Błąd rozpieczętowania
// znaczy zły klucz albo naruszoną treść — GCM nie rozróżnia tych dwóch przypadków.
func odpieczetuj(klucz, plik []byte) ([]byte, error) {
	pieczec, err := pieczecGCM(klucz)
	if err != nil {
		return nil, err
	}
	tresc := bytes.TrimSpace(plik[len(znacznikPostaci):])
	szyfrogram, err := base64.StdEncoding.DecodeString(string(tresc))
	if err != nil {
		return nil, fmt.Errorf("zapis base64 nieczytelny: %w", err)
	}
	if len(szyfrogram) < pieczec.NonceSize() {
		return nil, fmt.Errorf("treść krótsza od wartości jednorazowej")
	}
	jednorazowa := szyfrogram[:pieczec.NonceSize()]
	return pieczec.Open(nil, jednorazowa, szyfrogram[pieczec.NonceSize():], nil)
}

// pieczecGCM składa szyfr uwierzytelniający. AES-GCM, a nie sam AES, bo plik
// magazynu poświadczeń leży poza bazą i nikt poza tą pieczęcią nie wykaże, że nie został podmieniony.
func pieczecGCM(klucz []byte) (cipher.AEAD, error) {
	blok, err := aes.NewCipher(klucz)
	if err != nil {
		return nil, fmt.Errorf("dane: sejf: klucz odrzucony przez szyfr: %w", err)
	}
	pieczec, err := cipher.NewGCM(blok)
	if err != nil {
		return nil, fmt.Errorf("dane: sejf: nie można złożyć pieczęci: %w", err)
	}
	return pieczec, nil
}
