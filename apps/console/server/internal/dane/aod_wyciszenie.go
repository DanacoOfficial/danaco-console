// Wyciszenia warstwy overlay Always On Display i sygnały klas zdarzeń wyzwalających; wyciszenie sięga wszystkich powłok konta.
package dane

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"danacoconsole/shared"
)

// WyciszenieOverlay to wiersz tabeli `wyciszenie_nakladki` wraz z chwilą końca i rodzajem oraz zakresem zniesienia.
type WyciszenieOverlay struct {
	ID            int64
	Identyfikator string
	Rodzaj        shared.AodMuteKind
	Zakres        shared.AodMuteScope
	KluczZakresu  string
	NazwaZakresu  string
	KlasaZdarzen  shared.AodEventClass
	Urzadzenie    string
	// KonczySie jest chwilą końca w zapisie ISO-8601 UTC; pusty znaczy trwanie do zniesienia.
	KonczySie string
	Utworzono string
}

// SygnalOverlay to wiersz tabeli `sygnal_nakladki` niosący klasę zdarzenia wyzwalającego warstwę overlay Operatora.
type SygnalOverlay struct {
	ID              int64
	Identyfikator   string
	KlasaZdarzen    shared.AodEventClass
	Tresc           string
	ModulKod        string
	SesjaKod        string
	LiczbaWystapien int
	ZdarzyloSie     string
}

// RepozytoriumWyciszenOverlay jest kontraktem wyciszeń i sygnałów warstwy overlay: zapis, odczyt i zniesienie.
type RepozytoriumWyciszenOverlay interface {
	ZapiszWyciszenieOverlay(ctx context.Context,
		wyciszenie WyciszenieOverlay) (WyciszenieOverlay, bool, error)
	ZniesWyciszenieOverlay(ctx context.Context, identyfikator string) (bool, error)
	WyciszenieOverlayPoBycie(ctx context.Context,
		wzor WyciszenieOverlay) (WyciszenieOverlay, bool, error)
	WyciszeniaOverlay(ctx context.Context, teraz string) ([]WyciszenieOverlay, error)

	ZapiszSygnalOverlay(ctx context.Context, sygnal SygnalOverlay) (SygnalOverlay, error)
	SygnalyOverlay(ctx context.Context, wzor SygnalOverlay, granica int) ([]SygnalOverlay, error)
}

const (
	kolumnyWyciszenia = `id, identyfikator_zewnetrzny, rodzaj, zakres, klucz_zakresu,
	                     nazwa_zakresu, klasa_zdarzen, urzadzenie_id, konczy_sie, utworzono`

	zapiszWyciszenieOverlay = `INSERT INTO wyciszenie_nakladki
	                            (identyfikator_zewnetrzny, rodzaj, zakres, klucz_zakresu,
	                             nazwa_zakresu, klasa_zdarzen, urzadzenie_id, konczy_sie, konto_id)
	                            VALUES (?, ?, ?, ?, ?, ?, ?, ?, ` + WskazanieKonta + `)`

	pobierzWyciszenieOverlay = `SELECT ` + kolumnyWyciszenia +
		` FROM wyciszenie_nakladki WHERE identyfikator_zewnetrzny = ? AND ` + WarunekKonta

	pobierzWyciszeniePoBycie = `SELECT ` + kolumnyWyciszenia +
		` FROM wyciszenie_nakladki
		  WHERE rodzaj = ? AND zakres = ? AND klucz_zakresu = ? AND klasa_zdarzen = ? AND ` + WarunekKonta

	zniesWyciszenieOverlay = `DELETE FROM wyciszenie_nakladki WHERE identyfikator_zewnetrzny = ? AND ` + WarunekKonta

	// Wyciszenie czasowe po chwili końca przestaje być stanem platformy — znika przy pierwszym odczycie.
	usunWyciszeniaPrzeterminowane = `DELETE FROM wyciszenie_nakladki
	                                 WHERE konczy_sie <> '' AND konczy_sie <= ? AND ` + WarunekKonta

	listaWyciszenOverlay = `SELECT ` + kolumnyWyciszenia +
		` FROM wyciszenie_nakladki WHERE ` + WarunekKonta + ` ORDER BY utworzono ASC, id ASC`

	kolumnySygnalu = `id, identyfikator_zewnetrzny, klasa_zdarzen, tresc, modul_kod,
	                  sesja_kod, liczba_wystapien, zdarzylo_sie`

	zapiszSygnalOverlay = `INSERT INTO sygnal_nakladki
	                        (identyfikator_zewnetrzny, klasa_zdarzen, tresc, modul_kod,
	                         sesja_kod, liczba_wystapien, konto_id)
	                        VALUES (?, ?, ?, ?, ?, ?, ` + WskazanieKonta + `)`

	pobierzSygnalOverlay = `SELECT ` + kolumnySygnalu +
		` FROM sygnal_nakladki WHERE identyfikator_zewnetrzny = ? AND ` + WarunekKonta

	listaSygnalowOverlay = `SELECT ` + kolumnySygnalu +
		` FROM sygnal_nakladki
		  WHERE (? = '' OR klasa_zdarzen = ?)
		    AND (? = '' OR modul_kod = ?)
		    AND (? = '' OR sesja_kod = ?)
		    AND ` + WarunekKonta + `
		  ORDER BY zdarzylo_sie DESC, id DESC
		  LIMIT ?`
)

type repozytoriumWyciszenOverlay struct {
	zapytania *zapytania
}

func noweRepozytoriumWyciszenOverlay(z *zapytania) *repozytoriumWyciszenOverlay {
	return &repozytoriumWyciszenOverlay{zapytania: z}
}

// ZapiszWyciszenieOverlay zakłada wyciszenie; drugie żądanie tego samego bytu oddaje wiersz zastany, wyjąwszy czas trwania, który drugie żądanie zastępuje.
func (r *repozytoriumWyciszenOverlay) ZapiszWyciszenieOverlay(ctx context.Context,
	wyciszenie WyciszenieOverlay) (WyciszenieOverlay, bool, error) {

	if strings.TrimSpace(wyciszenie.Identyfikator) == "" {
		return WyciszenieOverlay{}, false, fmt.Errorf("dane: wyciszenie nakładki bez identyfikatora")
	}
	zastane, jest, err := r.WyciszenieOverlayPoBycie(ctx, wyciszenie)
	if err != nil {
		return WyciszenieOverlay{}, false, err
	}
	if jest {
		if wyciszenie.Rodzaj != shared.AodMuteKindTimed || zastane.KonczySie == wyciszenie.KonczySie {
			return zastane, false, nil
		}
		if _, err := r.ZniesWyciszenieOverlay(ctx, zastane.Identyfikator); err != nil {
			return WyciszenieOverlay{}, false, err
		}
	}
	polecenie, err := r.zapytania.przygotuj(ctx, zapiszWyciszenieOverlay)
	if err != nil {
		return WyciszenieOverlay{}, false, err
	}
	_, err = polecenie.ExecContext(ctx, wyciszenie.Identyfikator, string(wyciszenie.Rodzaj),
		string(wyciszenie.Zakres), wyciszenie.KluczZakresu, wyciszenie.NazwaZakresu,
		string(wyciszenie.KlasaZdarzen), wyciszenie.Urzadzenie, wyciszenie.KonczySie, KontoOperatora(ctx))
	if err != nil {
		return WyciszenieOverlay{}, false,
			fmt.Errorf("dane: nie można zapisać wyciszenia nakładki %q: %w",
				wyciszenie.Identyfikator, err)
	}
	polecenie, err = r.zapytania.przygotuj(ctx, pobierzWyciszenieOverlay)
	if err != nil {
		return WyciszenieOverlay{}, false, err
	}
	zapisane, err := odczytajWyciszenieOverlay(
		polecenie.QueryRowContext(ctx, wyciszenie.Identyfikator, KontoOperatora(ctx)))
	if err != nil {
		return WyciszenieOverlay{}, false,
			fmt.Errorf("dane: nieczytelne wyciszenie nakładki %q: %w", wyciszenie.Identyfikator, err)
	}
	return zapisane, true, nil
}

// ZniesWyciszenieOverlay usuwa z bazy danych wiersz wyciszenia warstwy overlay po jego identyfikatorze trwałym.
func (r *repozytoriumWyciszenOverlay) ZniesWyciszenieOverlay(ctx context.Context,
	identyfikator string) (bool, error) {

	if strings.TrimSpace(identyfikator) == "" {
		return false, fmt.Errorf("dane: zniesienie wyciszenia nakładki bez identyfikatora")
	}
	polecenie, err := r.zapytania.przygotuj(ctx, zniesWyciszenieOverlay)
	if err != nil {
		return false, err
	}
	wynik, err := polecenie.ExecContext(ctx, identyfikator, KontoOperatora(ctx))
	if err != nil {
		return false, fmt.Errorf("dane: nie można znieść wyciszenia nakładki %q: %w",
			identyfikator, err)
	}
	zmienione, err := wynik.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("dane: nieznany skutek zniesienia wyciszenia nakładki %q: %w",
			identyfikator, err)
	}
	return zmienione > 0, nil
}

// WyciszenieOverlayPoBycie odnajduje wyciszenie złożone z rodzaju i zakresu bytu, bez jego identyfikatora.
func (r *repozytoriumWyciszenOverlay) WyciszenieOverlayPoBycie(ctx context.Context,
	wzor WyciszenieOverlay) (WyciszenieOverlay, bool, error) {

	polecenie, err := r.zapytania.przygotuj(ctx, pobierzWyciszeniePoBycie)
	if err != nil {
		return WyciszenieOverlay{}, false, err
	}
	wyciszenie, err := odczytajWyciszenieOverlay(polecenie.QueryRowContext(ctx,
		string(wzor.Rodzaj), string(wzor.Zakres), wzor.KluczZakresu, string(wzor.KlasaZdarzen),
		KontoOperatora(ctx)))
	if errors.Is(err, sql.ErrNoRows) {
		return WyciszenieOverlay{}, false, nil
	}
	if err != nil {
		return WyciszenieOverlay{}, false,
			fmt.Errorf("dane: nieczytelne wyciszenie nakładki: %w", err)
	}
	return wyciszenie, true, nil
}

// WyciszeniaOverlay zwraca wyciszenia czynne o wskazanej chwili, usuwając po drodze wpisy przeterminowane.
func (r *repozytoriumWyciszenOverlay) WyciszeniaOverlay(ctx context.Context,
	teraz string) ([]WyciszenieOverlay, error) {

	if teraz != "" {
		polecenie, err := r.zapytania.przygotuj(ctx, usunWyciszeniaPrzeterminowane)
		if err != nil {
			return nil, err
		}
		if _, err := polecenie.ExecContext(ctx, teraz, KontoOperatora(ctx)); err != nil {
			return nil, fmt.Errorf("dane: nie można zdjąć przeterminowanych wyciszeń nakładki: %w", err)
		}
	}
	polecenie, err := r.zapytania.przygotuj(ctx, listaWyciszenOverlay)
	if err != nil {
		return nil, err
	}
	wiersze, err := polecenie.QueryContext(ctx, KontoOperatora(ctx))
	if err != nil {
		return nil, fmt.Errorf("dane: nie można odczytać wyciszeń nakładki: %w", err)
	}
	defer wiersze.Close()

	wykaz := []WyciszenieOverlay{}
	for wiersze.Next() {
		wyciszenie, err := odczytajWyciszenieOverlay(wiersze)
		if err != nil {
			return nil, fmt.Errorf("dane: nieczytelny wiersz wyciszeń nakładki: %w", err)
		}
		wykaz = append(wykaz, wyciszenie)
	}
	if err := wiersze.Err(); err != nil {
		return nil, fmt.Errorf("dane: przerwany odczyt wyciszeń nakładki: %w", err)
	}
	return wykaz, nil
}

// ZapiszSygnalOverlay odkłada sygnał klasy zdarzeń wyzwalających warstwę overlay wraz z chwilą jego wystąpienia.
func (r *repozytoriumWyciszenOverlay) ZapiszSygnalOverlay(ctx context.Context,
	sygnal SygnalOverlay) (SygnalOverlay, error) {

	if strings.TrimSpace(sygnal.Identyfikator) == "" {
		return SygnalOverlay{}, fmt.Errorf("dane: sygnał nakładki bez identyfikatora")
	}
	wystapienia := sygnal.LiczbaWystapien
	if wystapienia < 1 {
		wystapienia = 1
	}
	polecenie, err := r.zapytania.przygotuj(ctx, zapiszSygnalOverlay)
	if err != nil {
		return SygnalOverlay{}, err
	}
	_, err = polecenie.ExecContext(ctx, sygnal.Identyfikator, string(sygnal.KlasaZdarzen),
		sygnal.Tresc, sygnal.ModulKod, sygnal.SesjaKod, wystapienia, KontoOperatora(ctx))
	if err != nil {
		return SygnalOverlay{}, fmt.Errorf("dane: nie można zapisać sygnału nakładki %q: %w",
			sygnal.Identyfikator, err)
	}
	polecenie, err = r.zapytania.przygotuj(ctx, pobierzSygnalOverlay)
	if err != nil {
		return SygnalOverlay{}, err
	}
	zapisany, err := odczytajSygnalOverlay(polecenie.QueryRowContext(ctx, sygnal.Identyfikator, KontoOperatora(ctx)))
	if err != nil {
		return SygnalOverlay{}, fmt.Errorf("dane: nieczytelny sygnał nakładki %q: %w",
			sygnal.Identyfikator, err)
	}
	return zapisany, nil
}

// SygnalyOverlay zwraca sygnały zawężone niepustymi polami wzoru wyszukiwania klasy zdarzeń warstwy overlay.
func (r *repozytoriumWyciszenOverlay) SygnalyOverlay(ctx context.Context,
	wzor SygnalOverlay, granica int) ([]SygnalOverlay, error) {

	polecenie, err := r.zapytania.przygotuj(ctx, listaSygnalowOverlay)
	if err != nil {
		return nil, err
	}
	klasa := string(wzor.KlasaZdarzen)
	wiersze, err := polecenie.QueryContext(ctx, klasa, klasa, wzor.ModulKod, wzor.ModulKod,
		wzor.SesjaKod, wzor.SesjaKod, KontoOperatora(ctx), granicaWykazu(granica))
	if err != nil {
		return nil, fmt.Errorf("dane: nie można odczytać sygnałów nakładki: %w", err)
	}
	defer wiersze.Close()

	wykaz := []SygnalOverlay{}
	for wiersze.Next() {
		sygnal, err := odczytajSygnalOverlay(wiersze)
		if err != nil {
			return nil, fmt.Errorf("dane: nieczytelny wiersz sygnałów nakładki: %w", err)
		}
		wykaz = append(wykaz, sygnal)
	}
	if err := wiersze.Err(); err != nil {
		return nil, fmt.Errorf("dane: przerwany odczyt sygnałów nakładki: %w", err)
	}
	return wykaz, nil
}

// odczytajWyciszenieOverlay składa strukturę wyciszenia wprost z jednego wiersza wyniku zapytania SQL.
func odczytajWyciszenieOverlay(wiersz skaner) (WyciszenieOverlay, error) {
	var wyciszenie WyciszenieOverlay
	var rodzaj, zakres, klasa string
	err := wiersz.Scan(&wyciszenie.ID, &wyciszenie.Identyfikator, &rodzaj, &zakres,
		&wyciszenie.KluczZakresu, &wyciszenie.NazwaZakresu, &klasa, &wyciszenie.Urzadzenie,
		&wyciszenie.KonczySie, &wyciszenie.Utworzono)
	if err != nil {
		return WyciszenieOverlay{}, err
	}
	wyciszenie.Rodzaj = shared.AodMuteKind(rodzaj)
	wyciszenie.Zakres = shared.AodMuteScope(zakres)
	wyciszenie.KlasaZdarzen = shared.AodEventClass(klasa)
	return wyciszenie, nil
}

// odczytajSygnalOverlay składa strukturę sygnału warstwy overlay wprost z jednego wiersza wyniku zapytania do bazy.
func odczytajSygnalOverlay(wiersz skaner) (SygnalOverlay, error) {
	var sygnal SygnalOverlay
	var klasa string
	err := wiersz.Scan(&sygnal.ID, &sygnal.Identyfikator, &klasa, &sygnal.Tresc,
		&sygnal.ModulKod, &sygnal.SesjaKod, &sygnal.LiczbaWystapien, &sygnal.ZdarzyloSie)
	if err != nil {
		return SygnalOverlay{}, err
	}
	sygnal.KlasaZdarzen = shared.AodEventClass(klasa)
	return sygnal, nil
}
