// Odpowiedzialność pliku: ZAPIS do skrzynki Operatora — szkic odpowiedzi
// i oznaczenie listu; obie czynności robią dokładnie to, co zlecono, i nic
// ponadto.
package mailbox

import (
	"fmt"
	"strings"
	"time"

	"github.com/emersion/go-imap/v2"
)

// ZapiszSzkic odkłada szkic w folderze szkiców i oddaje go w kształcie
// nagłówka; wskazanie poprzedni (niepuste) kasuje poprzednią wersję szkicu.
func (k *Klient) ZapiszSzkic(w Wychodzacy, poprzedni string) (Naglowek, error) {
	defer k.pilnuj(limitKomendyIMAP)()
	dokument, err := zlozWychodzacy(w)
	if err != nil {
		return Naglowek{}, err
	}
	folder, err := k.odnajdzFolder(imap.MailboxAttrDrafts, FolderSzkicow)
	if err != nil {
		return Naglowek{}, err
	}
	// Poprzednia wersja musi leżeć w folderze szkiców: identyfikator z żądania
	// nie wolno użyć do skasowania listu z INBOX ani z innego folderu. Błąd
	// idzie PRZED zapisem, żeby odmowa nie zostawiała osieroconego szkicu.
	if poprzedni = strings.TrimSpace(poprzedni); poprzedni != "" {
		if err := sprawdzPoprzedniSzkic(poprzedni, folder); err != nil {
			return Naglowek{}, err
		}
	}

	uid, err := k.dolozDoFolderu(folder, dokument, []imap.Flag{imap.FlagDraft, imap.FlagSeen})
	if err != nil {
		return Naglowek{}, err
	}
	if poprzedni != "" {
		// Niepowodzenie kasowania POPRZEDNIEJ wersji nie jest odmową komendy:
		// nowy szkic już leży w skrzynce.
		_ = k.usunWiadomosc(poprzedni)
	}
	return k.naglowekPo(folder, uid)
}

// Oznacz zmienia znaczniki listu — obsługuje mail.message.flag; wskazanie
// puste (nil) zostawia znacznik NIETKNIĘTY, zgodnie z opisem kontraktu.
func (k *Klient) Oznacz(identyfikator string, nieprzeczytana, wyrozniona *bool) (Naglowek, error) {
	defer k.pilnuj(limitKomendyIMAP)()
	folder, uid, waznosc, err := rozbierzIdentyfikatorZWaznoscia(identyfikator)
	if err != nil {
		return Naglowek{}, err
	}
	wybrany, err := k.imap.Select(folder, nil).Wait()
	if err != nil {
		return Naglowek{}, fmt.Errorf("skrzynka nie ma folderu %q albo nie daje do niego zapisu: %w", folder, err)
	}
	if err := sprawdzWaznoscUID(identyfikator, waznosc, wybrany); err != nil {
		return Naglowek{}, err
	}

	// Dwie osobne komendy STORE, bo jedna dokłada znaczniki, a druga je
	// zdejmuje.
	dokladane, zdejmowane := znacznikiZmiany(nieprzeczytana, wyrozniona)
	for operacja, znaczniki := range map[imap.StoreFlagsOp][]imap.Flag{
		imap.StoreFlagsAdd: dokladane,
		imap.StoreFlagsDel: zdejmowane,
	} {
		if len(znaczniki) == 0 {
			continue
		}
		polecenie := k.imap.Store(imap.UIDSetNum(uid), &imap.StoreFlags{
			Op: operacja, Silent: true, Flags: znaczniki,
		}, nil)
		if err := polecenie.Close(); err != nil {
			return Naglowek{}, fmt.Errorf("serwer poczty odmówił zmiany oznaczeń wiadomości %s: %w",
				identyfikator, err)
		}
	}
	return k.naglowekPo(folder, uid)
}

// maZnacznik mówi, czy wykaz znaczników zawiera dany znacznik.
func maZnacznik(znaczniki []imap.Flag, szukany imap.Flag) bool {
	for _, z := range znaczniki {
		if strings.EqualFold(string(z), string(szukany)) {
			return true
		}
	}
	return false
}

// znacznikiZmiany przekłada żądanie kontraktu na dwie listy znaczników
// IMAP; nieprzeczytana jest odwrotnością znacznika Seen w protokole.
func znacznikiZmiany(nieprzeczytana, wyrozniona *bool) (dokladane, zdejmowane []imap.Flag) {
	if nieprzeczytana != nil {
		if *nieprzeczytana {
			zdejmowane = append(zdejmowane, imap.FlagSeen)
		} else {
			dokladane = append(dokladane, imap.FlagSeen)
		}
	}
	if wyrozniona != nil {
		if *wyrozniona {
			dokladane = append(dokladane, imap.FlagFlagged)
		} else {
			zdejmowane = append(zdejmowane, imap.FlagFlagged)
		}
	}
	return dokladane, zdejmowane
}

// dolozDoFolderu wykonuje APPEND i oddaje UID dołożonej wiadomości; UID
// bywa nieznany, gdy serwer nie wspiera rozszerzenia UIDPLUS.
func (k *Klient) dolozDoFolderu(folder string, dokument []byte, znaczniki []imap.Flag) (imap.UID, error) {
	polecenie := k.imap.Append(folder, int64(len(dokument)), &imap.AppendOptions{
		Flags: znaczniki,
		Time:  time.Now(),
	})
	if _, err := polecenie.Write(dokument); err != nil {
		return 0, fmt.Errorf("serwer poczty przerwał zapis do folderu %q: %w", folder, err)
	}
	if err := polecenie.Close(); err != nil {
		return 0, fmt.Errorf("serwer poczty przerwał zapis do folderu %q: %w", folder, err)
	}
	dane, err := polecenie.Wait()
	if err != nil {
		return 0, fmt.Errorf("serwer poczty odmówił zapisu do folderu %q: %w", folder, err)
	}
	if dane == nil {
		return 0, nil
	}
	return dane.UID, nil
}

// sprawdzPoprzedniSzkic odmawia, gdy identyfikator nie wskazuje folderu
// szkiców (B-N01: kasowanie dowolnej wiadomości przez draftId).
func sprawdzPoprzedniSzkic(identyfikator, folderSzkicow string) error {
	folder, _, err := rozbierzIdentyfikator(identyfikator)
	if err != nil {
		return err
	}
	if folder != folderSzkicow {
		return fmt.Errorf("draftId %q wskazuje folder %q, a szkice leżą w %q — "+
			"serwer kasuje poprzednią wersję tylko spośród szkiców", identyfikator, folder, folderSzkicow)
	}
	return nil
}

// usunWiadomosc kasuje wiadomość na dobre: znacznik Deleted plus UID EXPUNGE
// tej jednej wiadomości (cudze listy ze znacznikiem Deleted zostają). Wiadomość
// bez znacznika Draft nie jest szkicem i nie jest kasowana.
func (k *Klient) usunWiadomosc(identyfikator string) error {
	folder, uid, waznosc, err := rozbierzIdentyfikatorZWaznoscia(identyfikator)
	if err != nil {
		return err
	}
	wybrany, err := k.imap.Select(folder, nil).Wait()
	if err != nil {
		return err
	}
	if err := sprawdzWaznoscUID(identyfikator, waznosc, wybrany); err != nil {
		return err
	}
	znaczniki, err := k.imap.Fetch(imap.UIDSetNum(uid), &imap.FetchOptions{UID: true, Flags: true}).Collect()
	if err != nil {
		return err
	}
	if len(znaczniki) == 0 || !maZnacznik(znaczniki[0].Flags, imap.FlagDraft) {
		return fmt.Errorf("wiadomość %s nie jest szkicem (brak znacznika Draft) — nie kasuję", identyfikator)
	}
	polecenie := k.imap.Store(imap.UIDSetNum(uid), &imap.StoreFlags{
		Op: imap.StoreFlagsAdd, Silent: true, Flags: []imap.Flag{imap.FlagDeleted},
	}, nil)
	if err := polecenie.Close(); err != nil {
		return err
	}
	// UID EXPUNGE (UIDPLUS) usuwa tylko wskazaną wiadomość; bez UIDPLUS
	// zostawiamy znacznik Deleted zamiast wymiatać cudze listy zwykłym EXPUNGE.
	return k.imap.UIDExpunge(imap.UIDSetNum(uid)).Close()
}

// odnajdzFolder pyta serwer o folder o danym przeznaczeniu (Drafts, Sent)
// i schodzi na nazwę domyślną dopiero wtedy, gdy serwer znacznika nie oddał.
func (k *Klient) odnajdzFolder(przeznaczenie imap.MailboxAttr, domyslny string) (string, error) {
	wykaz, err := k.imap.List("", "*", &imap.ListOptions{SelectSpecialUse: true}).Collect()
	if err == nil {
		for _, folder := range wykaz {
			for _, cecha := range folder.Attrs {
				if cecha == przeznaczenie {
					return folder.Mailbox, nil
				}
			}
		}
	}
	// Folder domyślny musi ISTNIEĆ przed dołożeniem; CREATE na folderze
	// zastanym pomijane świadomie.
	_ = k.imap.Create(domyslny, nil).Wait()
	return domyslny, nil
}

// naglowekPo odczytuje wiadomość PO zmianie, żeby odpowiedź opisywała stan
// rzeczywisty, a nie zamierzony; UID zerowy bierze wiadomość najświeższą.
func (k *Klient) naglowekPo(folder string, uid imap.UID) (Naglowek, error) {
	if uid == 0 {
		wykaz, _, err := k.Wykaz(Zawezenie{Folder: folder, Granica: 1})
		if err != nil {
			return Naglowek{}, err
		}
		if len(wykaz) == 0 {
			return Naglowek{}, fmt.Errorf("folder %q jest pusty tuż po zapisie — "+
				"serwer poczty przyjął wiadomość, ale jej nie pokazuje", folder)
		}
		return wykaz[0], nil
	}
	list, err := k.Pobierz(zlozIdentyfikator(folder, uid), false)
	if err != nil {
		return Naglowek{}, err
	}
	return list.Naglowek, nil
}
