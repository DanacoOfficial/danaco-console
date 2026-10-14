package models

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
)

// Rejestr jest jeden na proces, więc odczyt idzie bez warunku konta (decyzja 34);
// wiersz niesie wskazanie konta i po nim rejestr rozstrzyga każde użycie kanału.
const zapytanieOKanaly = `
SELECT id, kod, nazwa, dostawca, identyfikator_modelu, rodzaj_kanalu,
       COALESCE(konto_dostawcy_id, 0), COALESCE(poswiadczenie_odwolanie, ''),
       COALESCE(parametry_json, '{}'), multimodalny, aktywny, kolejnosc, utworzono,
       COALESCE(konto_id, 0)
  FROM kanal_modelu
 ORDER BY kolejnosc, kod`

// Konto najstarsze włada wierszami sprzed rozdzielenia kont i przyjmuje żądanie
// bez rozpoznanego konta — tak samo rozstrzyga dane.WarunekKonta w zapytaniach.
const zapytanieOKontoNajstarsze = `
SELECT COALESCE((SELECT id FROM konto_wlasciciela ORDER BY id LIMIT 1), 0)`

// odpytujacy jest tą częścią *sql.DB, której źródło rzeczywiście używa.
// Dzięki temu rejestr da się zasilić także z transakcji.
type odpytujacy interface {
	QueryContext(ctx context.Context, zapytanie string, argumenty ...any) (*sql.Rows, error)
}

// zrodloBazy czyta wiersze rejestru kanałów z tabeli kanal_modelu bazy produktu
// i przenosi je na definicje kanałów.
type zrodloBazy struct {
	db odpytujacy
}

// NoweZrodloBazy składa źródło wierszy rejestru nad już otwartą bazą, gotowe do
// odczytu przez Definicje.
func NoweZrodloBazy(db odpytujacy) *zrodloBazy {
	return &zrodloBazy{db: db}
}

// Definicje odczytuje komplet wierszy tabeli kanal_modelu — także nieczynne,
// bo o pominięciu nieczynnego kanału rozstrzyga rejestr, nie zapytanie.
func (z *zrodloBazy) Definicje(ctx context.Context) ([]Definicja, error) {
	if z == nil || z.db == nil {
		return nil, fmt.Errorf("models: źródło kanałów bez bazy")
	}
	najstarsze, err := z.kontoNajstarsze(ctx)
	if err != nil {
		return nil, err
	}
	wiersze, err := z.db.QueryContext(ctx, zapytanieOKanaly)
	if err != nil {
		return nil, fmt.Errorf("models: odczyt rejestru kanałów: %w", err)
	}
	defer wiersze.Close()

	definicje := make([]Definicja, 0, 8)
	for wiersze.Next() {
		d, err := odczytajWiersz(wiersze)
		if err != nil {
			return nil, err
		}
		d.ustawKonto(najstarsze)
		definicje = append(definicje, d)
	}
	if err := wiersze.Err(); err != nil {
		return nil, fmt.Errorf("models: odczyt rejestru kanałów: %w", err)
	}
	return definicje, nil
}

// odczytajWiersz przenosi jeden rekord tabeli kanal_modelu na wartość typu
// Definicja gotową do wpisania do rejestru.
func odczytajWiersz(wiersze *sql.Rows) (Definicja, error) {
	var (
		d             Definicja
		parametryJSON string
		multimodalny  int
		aktywny       int
	)
	err := wiersze.Scan(&d.Id, &d.Kod, &d.Nazwa, &d.Dostawca, &d.Model, &d.Rodzaj,
		&d.KontoDostawcyId, &d.PoswiadczenieOdwolanie, &parametryJSON,
		&multimodalny, &aktywny, &d.Kolejnosc, &d.Utworzono, &d.KontoId)
	if err != nil {
		return Definicja{}, fmt.Errorf("models: wiersz rejestru kanałów: %w", err)
	}
	d.Multimodalny = multimodalny != 0
	d.Aktywny = aktywny != 0
	d.Parametry = odczytajParametry(parametryJSON)
	return d, nil
}

// kontoNajstarsze odczytuje konto, do którego rejestr sprowadza wiersz bez
// wskazania i żądanie bez rozpoznanego konta. Instalacja przed rejestracją
// oddaje zero i wtedy wszystkie wiersze stoją przy koncie zerowym.
func (z *zrodloBazy) kontoNajstarsze(ctx context.Context) (int64, error) {
	wiersze, err := z.db.QueryContext(ctx, zapytanieOKontoNajstarsze)
	if err != nil {
		return 0, fmt.Errorf("models: odczyt konta najstarszego: %w", err)
	}
	defer wiersze.Close()

	var konto int64
	if wiersze.Next() {
		if err := wiersze.Scan(&konto); err != nil {
			return 0, fmt.Errorf("models: odczyt konta najstarszego: %w", err)
		}
	}
	if err := wiersze.Err(); err != nil {
		return 0, fmt.Errorf("models: odczyt konta najstarszego: %w", err)
	}
	return konto, nil
}

// ustawKonto sprowadza wiersz do konta, które nim włada: kolumna pusta znaczy
// wiersz sprzed rozdzielenia kont, a taki należy do konta najstarszego.
func (d *Definicja) ustawKonto(najstarsze int64) {
	if d.KontoId == 0 {
		d.KontoId = najstarsze
	}
	d.KontoNajstarsze = d.KontoId == najstarsze
}

// odczytajParametry rozpakowuje kolumnę parametry_json. Treść nieczytelna daje
// pusty zestaw parametrów zamiast błędu całego odczytu: jeden zepsuty wiersz
// nie może wygasić rejestru kanałów.
func odczytajParametry(surowe string) map[string]any {
	parametry := map[string]any{}
	if surowe == "" {
		return parametry
	}
	if err := json.Unmarshal([]byte(surowe), &parametry); err != nil {
		return map[string]any{}
	}
	return parametry
}
