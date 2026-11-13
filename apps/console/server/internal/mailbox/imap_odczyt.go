// Odpowiedzialność pliku: odczyt skrzynki — foldery, wykaz nagłówków
// i pobranie jednego listu w całości wraz z załącznikami; zapis leży
// osobno.
package mailbox

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/emersion/go-imap/v2"
)

// MaksRozmiarListu to największy list (RFC822.SIZE), jaki Pobierz ściąga do
// pamięci; większy kończy się odmową z nazwanym powodem.
const MaksRozmiarListu = 25 << 20

// dlugoscZapowiedzi to ile bajtów treści wystarcza, żeby rozpoznać sprawę,
// bez ściągania całej wiadomości z serwera.
const dlugoscZapowiedzi = 512

// sekcjaZapowiedzi opisuje część pierwszą listu, przyciętą do zapowiedzi;
// sekcja TEXT znaczy w IMAP wszystko po nagłówkach, nie treść.
func sekcjaZapowiedzi() *imap.FetchItemBodySection {
	return &imap.FetchItemBodySection{
		Part:    []int{1},
		Partial: &imap.SectionPartial{Offset: 0, Size: dlugoscZapowiedzi},
		Peek:    true,
	}
}

// Foldery oddaje wszystkie foldery skrzynki — obsługuje mail.folder.list,
// bez zawężenia po przeznaczeniu ani po zawartości.
func (k *Klient) Foldery() ([]string, error) {
	defer k.pilnuj(limitKomendyIMAP)()
	wykaz, err := k.imap.List("", "*", nil).Collect()
	if err != nil {
		return nil, fmt.Errorf("serwer poczty nie oddał wykazu folderów: %w", err)
	}
	nazwy := make([]string, 0, len(wykaz))
	for _, folder := range wykaz {
		nazwy = append(nazwy, folder.Mailbox)
	}
	sort.Strings(nazwy)
	return nazwy, nil
}

// Wykaz oddaje nagłówki listów pasujących do zawężenia, od najnowszego,
// wraz z liczbą wszystkich pasujących — obsługuje mail.message.list.
func (k *Klient) Wykaz(z Zawezenie) ([]Naglowek, int, error) {
	defer k.pilnuj(limitKomendyIMAP)()
	folder := nazwaFolderu(z.Folder, FolderOdebranych)
	wybrany, err := k.imap.Select(folder, &imap.SelectOptions{ReadOnly: true}).Wait()
	if err != nil {
		return nil, 0, fmt.Errorf("skrzynka nie ma folderu %q albo nie daje do niego dostępu: %w", folder, err)
	}

	warunki := &imap.SearchCriteria{}
	if fraza := strings.TrimSpace(z.Fraza); fraza != "" {
		// TEXT przeszukuje nagłówki i treść — dokładnie to, co obiecuje pole
		// query kontraktu.
		warunki.Text = append(warunki.Text, fraza)
	}
	if nadawca := strings.TrimSpace(z.Nadawca); nadawca != "" {
		warunki.Header = append(warunki.Header, imap.SearchCriteriaHeaderField{Key: "From", Value: nadawca})
	}
	if !z.Od.IsZero() {
		// SINCE porównuje samą datę wewnętrzną, tak stanowi RFC 3501; godziny
		// z żądania są tracone.
		warunki.Since = z.Od
	}
	if z.TylkoNieprzeczytane {
		warunki.NotFlag = append(warunki.NotFlag, imap.FlagSeen)
	}

	wynik, err := k.imap.UIDSearch(warunki, nil).Wait()
	if err != nil {
		return nil, 0, fmt.Errorf("serwer poczty odmówił szukania w folderze %q: %w", folder, err)
	}
	uidy := wynik.AllUIDs()
	if len(uidy) == 0 {
		return []Naglowek{}, 0, nil
	}
	wszystkich := len(uidy)

	// Od najnowszego: UID rośnie z czasem doręczenia, porządek malejący jest
	// porządkiem od najnowszej.
	sort.Slice(uidy, func(i, j int) bool { return uidy[i] > uidy[j] })
	if z.Granica > 0 && len(uidy) > z.Granica {
		uidy = uidy[:z.Granica]
	}

	wiadomosci, err := k.imap.Fetch(imap.UIDSetNum(uidy...), &imap.FetchOptions{
		UID:           true,
		Flags:         true,
		Envelope:      true,
		InternalDate:  true,
		BodyStructure: &imap.FetchItemBodyStructure{Extended: true},
		BodySection:   []*imap.FetchItemBodySection{sekcjaZapowiedzi()},
	}).Collect()
	if err != nil {
		return nil, 0, fmt.Errorf("serwer poczty nie oddał nagłówków z folderu %q: %w", folder, err)
	}

	naglowki := make([]Naglowek, 0, len(wiadomosci))
	for _, w := range wiadomosci {
		naglowki = append(naglowki, zlozNaglowek(folder, wybrany.UIDValidity, w))
	}
	// FETCH oddaje wiadomości w porządku numerów, nie zamówionych UID-ów —
	// porządek wraca ustawiony.
	sort.SliceStable(naglowki, func(i, j int) bool {
		return naglowki[i].Chwila.After(naglowki[j].Chwila)
	})
	return naglowki, wszystkich, nil
}

// Pobierz ściąga jeden list w całości — treść i bajty załączników; obsługuje
// mail.message.get, krok przeanalizuj ten list.
func (k *Klient) Pobierz(identyfikator string, zZalacznikami bool) (List, error) {
	defer k.pilnuj(limitKomendyIMAP)()
	folder, uid, waznosc, err := rozbierzIdentyfikatorZWaznoscia(identyfikator)
	if err != nil {
		return List{}, err
	}
	wybrany, err := k.imap.Select(folder, &imap.SelectOptions{ReadOnly: true}).Wait()
	if err != nil {
		return List{}, fmt.Errorf("skrzynka nie ma folderu %q albo nie daje do niego dostępu: %w", folder, err)
	}
	if err := sprawdzWaznoscUID(identyfikator, waznosc, wybrany); err != nil {
		return List{}, err
	}

	// Rozmiar sprawdzany PRZED ściągnięciem treści: list większy od progu
	// nie trafia do pamięci rdzenia.
	rozmiary, err := k.imap.Fetch(imap.UIDSetNum(uid), &imap.FetchOptions{
		UID: true, RFC822Size: true,
	}).Collect()
	if err != nil {
		return List{}, fmt.Errorf("serwer poczty nie podał rozmiaru wiadomości %s: %w", identyfikator, err)
	}
	if len(rozmiary) > 0 && rozmiary[0].RFC822Size > MaksRozmiarListu {
		return List{}, fmt.Errorf("wiadomość %s ma %d bajtów — ponad limit %d bajtów; "+
			"otwórz ją w kliencie poczty Operatora", identyfikator, rozmiary[0].RFC822Size, MaksRozmiarListu)
	}

	wiadomosci, err := k.imap.Fetch(imap.UIDSetNum(uid), &imap.FetchOptions{
		UID:          true,
		Flags:        true,
		Envelope:     true,
		InternalDate: true,
		// Cała wiadomość jednym kawałkiem; rozbiór MIME idzie w list.go, żeby
		// nie dublować odczytu sekcji.
		BodySection: []*imap.FetchItemBodySection{{Peek: true}},
	}).Collect()
	if err != nil {
		return List{}, fmt.Errorf("serwer poczty nie oddał wiadomości %s: %w", identyfikator, err)
	}
	if len(wiadomosci) == 0 {
		return List{}, fmt.Errorf("w folderze %q nie ma wiadomości o identyfikatorze %s — "+
			"list mógł zostać przeniesiony albo usunięty w kliencie poczty Operatora", folder, identyfikator)
	}

	surowy := wiadomosci[0].FindBodySection(&imap.FetchItemBodySection{Peek: true})
	if surowy == nil {
		surowy = wiadomosci[0].FindBodySection(&imap.FetchItemBodySection{})
	}
	list := List{Naglowek: zlozNaglowek(folder, wybrany.UIDValidity, wiadomosci[0])}
	if len(surowy) == 0 {
		return list, fmt.Errorf("serwer poczty oddał wiadomość %s bez treści", identyfikator)
	}

	tresc, zalaczniki, err := rozbierzList(surowy)
	if err != nil {
		return list, fmt.Errorf("treść wiadomości %s jest nieczytelna: %w", identyfikator, err)
	}
	list.Tresc = tresc
	if zZalacznikami {
		list.Zalaczniki = zalaczniki
	}
	// Nazwy załączników pochodzą z rozebranej treści, nie z BODYSTRUCTURE, bo
	// niesie ona bajty Operatora.
	list.NazwyZalacznikow = nazwyZalacznikow(zalaczniki)
	return list, nil
}

// nazwyZalacznikow wyciąga same nazwy — do pola wykazu kontraktu, bez
// treści bajtów, które niesie osobne pole załączników.
func nazwyZalacznikow(zalaczniki []Zalacznik) []string {
	if len(zalaczniki) == 0 {
		return nil
	}
	nazwy := make([]string, 0, len(zalaczniki))
	for _, z := range zalaczniki {
		nazwy = append(nazwy, z.Nazwa)
	}
	return nazwy
}

// zlozIdentyfikator skleja folder z UID-em, w postaci używanej przez
// Naglowek.Identyfikator wszędzie w tym pakiecie.
func zlozIdentyfikator(folder string, uid imap.UID) string {
	return folder + ":" + strconv.FormatUint(uint64(uid), 10)
}

// zlozIdentyfikatorZWaznoscia dokłada do identyfikatora UIDVALIDITY folderu
// (folder:UID@WAŻNOŚĆ). Gdy serwer zmieni UIDVALIDITY, UID-y przestają
// wskazywać te same listy, a destrukcyjna operacja trafiłaby w inny list;
// z ważnością w identyfikatorze taka operacja kończy się odmową. Postać
// starsza (folder:UID) pozostaje przyjmowana, bez kontroli.
func zlozIdentyfikatorZWaznoscia(folder string, waznosc uint32, uid imap.UID) string {
	id := zlozIdentyfikator(folder, uid)
	if waznosc == 0 {
		return id
	}
	return id + "@" + strconv.FormatUint(uint64(waznosc), 10)
}

// rozbierzIdentyfikator rozdziela parę folder:UID (z opcjonalną ważnością
// UID-ów) po ostatnim dwukropku, bo nazwa folderu ma prawo go zawierać,
// a UID nigdy.
func rozbierzIdentyfikator(identyfikator string) (string, imap.UID, error) {
	folder, uid, _, err := rozbierzIdentyfikatorZWaznoscia(identyfikator)
	return folder, uid, err
}

// rozbierzIdentyfikatorZWaznoscia oddaje także UIDVALIDITY zapisane w
// identyfikatorze; zero znaczy postać starszą, bez ważności.
func rozbierzIdentyfikatorZWaznoscia(identyfikator string) (string, imap.UID, uint32, error) {
	identyfikator = strings.TrimSpace(identyfikator)
	granica := strings.LastIndex(identyfikator, ":")
	if granica <= 0 || granica == len(identyfikator)-1 {
		return "", 0, 0, fmt.Errorf("identyfikator wiadomości %q nie ma postaci folder:UID — "+
			"weź go z wyniku mail.message.list, serwer go nie zgaduje", identyfikator)
	}
	reszta := identyfikator[granica+1:]
	var waznosc uint64
	if poz := strings.Index(reszta, "@"); poz >= 0 {
		w, err := strconv.ParseUint(reszta[poz+1:], 10, 32)
		if err != nil || w == 0 {
			return "", 0, 0, fmt.Errorf("identyfikator wiadomości %q niesie nieczytelną ważność UID-ów", identyfikator)
		}
		waznosc, reszta = w, reszta[:poz]
	}
	numer, err := strconv.ParseUint(reszta, 10, 32)
	if err != nil {
		return "", 0, 0, fmt.Errorf("identyfikator wiadomości %q nie niesie liczbowego UID-u: %w", identyfikator, err)
	}
	return identyfikator[:granica], imap.UID(numer), uint32(waznosc), nil
}

// sprawdzWaznoscUID odmawia, gdy ważność UID-ów folderu zmieniła się od
// wydania identyfikatora: UID wskazywałby wtedy inny list.
func sprawdzWaznoscUID(identyfikator string, zapisana uint32, wybrany *imap.SelectData) error {
	if zapisana == 0 || wybrany == nil || wybrany.UIDValidity == 0 || wybrany.UIDValidity == zapisana {
		return nil
	}
	return fmt.Errorf("identyfikator %s jest przestarzały — serwer poczty zmienił numerację listów "+
		"w folderze (UIDVALIDITY %d, było %d); odśwież wykaz mail.message.list", identyfikator, wybrany.UIDValidity, zapisana)
}

// nazwaFolderu bierze folder wskazany, a przy jego braku — domyślny dla
// tej rodziny czynności skrzynki pocztowej.
func nazwaFolderu(wskazany, domyslny string) string {
	if s := strings.TrimSpace(wskazany); s != "" {
		return s
	}
	return domyslny
}

// adresy zamienia koperty IMAP na adresy tekstowe; koperta bez adresu
// (początek grupy) jest pomijana, żeby nie wyglądać jak odbiorca.
func adresy(lista []imap.Address) []string {
	wynik := make([]string, 0, len(lista))
	for _, a := range lista {
		if adres := a.Addr(); adres != "" {
			wynik = append(wynik, adres)
		}
	}
	if len(wynik) == 0 {
		return nil
	}
	return wynik
}

// pierwszyAdres oddaje pierwszy adres listy albo pustkę, gdy nadawca jest
// jeden, ale koperta niesie go listą adresów.
func pierwszyAdres(lista []imap.Address) string {
	if a := adresy(lista); len(a) > 0 {
		return a[0]
	}
	return ""
}

// czyNieprzeczytana czyta brak znacznika Seen; odwrotność jest tu
// zamierzona, bo IMAP nie ma znacznika nieprzeczytana.
func czyNieprzeczytana(znaczniki []imap.Flag) bool {
	for _, z := range znaczniki {
		if z == imap.FlagSeen {
			return false
		}
	}
	return true
}

// chwilaListu bierze datę z nagłówka listu, a gdy jej nie ma — chwilę
// doręczenia; kolejność wynika z pytania kontraktu o czas nadania.
func chwilaListu(koperta *imap.Envelope, doreczono time.Time) time.Time {
	if koperta != nil && !koperta.Date.IsZero() {
		return koperta.Date
	}
	return doreczono
}
