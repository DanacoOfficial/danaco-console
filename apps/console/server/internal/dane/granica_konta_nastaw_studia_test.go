// Sprawdzian mierzy granicę konta na nastawach pracy Studia: dwa konta na jednej
// instalacji stoją w oknie o tej samej nazwie, a nastawa jednego — odstęp
// autozapisu i skala widoku — nie jest widoczna dla drugiego.
package dane

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"danacoconsole/server/internal/store"
)

// Nazwa okna przychodzi od klienta i jest wspólna między kontami; to ona była
// dotąd całym adresem wiersza nastaw.
const oknoNastawSprawdzianu = "studio-glowne"

// dwaKonta zakłada bazę wraz z dwoma kontami Operatora i oddaje składnicę Studia
// oraz konteksty żądań obu kont — takie, jakie stawia bramka po rozpoznaniu sesji.
// Nastawy pracy stoją na typie własnym pakietu, poza interfejsem RepozytoriumStudia.
func dwaKonta(t *testing.T) (*repozytoriumStudia, context.Context, context.Context) {
	t.Helper()
	ctx := context.Background()

	baza, err := store.Otworz(filepath.Join(t.TempDir(), "dane.sqlite"))
	if err != nil {
		t.Fatalf("nie można otworzyć bazy: %v", err)
	}
	t.Cleanup(func() { _ = baza.Zamknij() })

	zestaw, err := Otworz(ctx, baza)
	if err != nil {
		t.Fatalf("nie można otworzyć repozytoriów: %v", err)
	}
	t.Cleanup(func() { _ = zestaw.Zamknij() })

	pierwsze, err := zestaw.KontoWlasciciela.ZalozKonto(ctx, KontoWlasciciela{
		Login: "pierwszy", Email: "pierwszy@danaco.sprawdzian", Potwierdzone: true, Utworzono: 1,
	})
	if err != nil {
		t.Fatalf("nie można założyć konta pierwszego: %v", err)
	}
	drugie, err := zestaw.KontoWlasciciela.ZalozKonto(ctx, KontoWlasciciela{
		Login: "drugi", Email: "drugi@danaco.sprawdzian", Potwierdzone: true, Utworzono: 2,
	})
	if err != nil {
		t.Fatalf("nie można założyć konta drugiego: %v", err)
	}
	skladnica, jest := zestaw.Studio.(*repozytoriumStudia)
	if !jest {
		t.Fatalf("składnica Studia jest typu %T, a nastawy pracy stoją na typie własnym", zestaw.Studio)
	}
	return skladnica, ZKontemOperatora(ctx, pierwsze), ZKontemOperatora(ctx, drugie)
}

// TestNastawaAutozapisuNieWychodziPozaKonto mierzy skutek: po zapisie konta
// pierwszego konto drugie ma dalej widzieć wartości domyślne, a jego własny
// zapis nie ma ruszyć nastawy pierwszego.
func TestNastawaAutozapisuNieWychodziPozaKonto(t *testing.T) {
	skladnica, pierwsze, drugie := dwaKonta(t)

	nastawaPierwszego, err := skladnica.NastawaPracy(pierwsze, oknoNastawSprawdzianu, nil)
	if err != nil {
		t.Fatalf("nie można odczytać nastaw pracy konta pierwszego: %v", err)
	}
	nastawaPierwszego.AutozapisCzynny = true
	nastawaPierwszego.AutozapisOdstepSekund = 600
	nastawaPierwszego.KopieIleZachowac = 7
	if err := skladnica.ZapiszNastaweAutozapisu(pierwsze, nastawaPierwszego); err != nil {
		t.Fatalf("nie można zapisać nastaw autozapisu konta pierwszego: %v", err)
	}

	nastawaDrugiego, err := skladnica.NastawaPracy(drugie, oknoNastawSprawdzianu, nil)
	if err != nil {
		t.Fatalf("nie można odczytać nastaw pracy konta drugiego: %v", err)
	}
	if nastawaDrugiego.ID == nastawaPierwszego.ID {
		t.Fatalf("oba konta trafiły w jeden wiersz nastaw (%d) — okno o tej samej nazwie"+
			" znaczy dla nich to samo miejsce zapisu", nastawaDrugiego.ID)
	}
	if nastawaDrugiego.AutozapisOdstepSekund != 120 {
		t.Errorf("konto drugie widzi odstęp autozapisu %d sekund zamiast domyślnych 120 —"+
			" czyta nastawę konta pierwszego", nastawaDrugiego.AutozapisOdstepSekund)
	}
	if nastawaDrugiego.AutozapisCzynny {
		t.Error("konto drugie zastało autozapis włączony, choć włączyło go konto pierwsze")
	}
	if nastawaDrugiego.KopieIleZachowac != 20 {
		t.Errorf("konto drugie widzi zasadę wygasania kopii %d zamiast domyślnych 20",
			nastawaDrugiego.KopieIleZachowac)
	}

	nastawaDrugiego.AutozapisOdstepSekund = 30
	if err := skladnica.ZapiszNastaweAutozapisu(drugie, nastawaDrugiego); err != nil {
		t.Fatalf("nie można zapisać nastaw autozapisu konta drugiego: %v", err)
	}
	powtorne, err := skladnica.NastawaPracy(pierwsze, oknoNastawSprawdzianu, nil)
	if err != nil {
		t.Fatalf("nie można odczytać nastaw pracy konta pierwszego po zapisie drugiego: %v", err)
	}
	if powtorne.AutozapisOdstepSekund != 600 {
		t.Errorf("zapis konta drugiego nadpisał odstęp autozapisu konta pierwszego:"+
			" %d zamiast 600", powtorne.AutozapisOdstepSekund)
	}
}

// TestNastawaWidokuNieWychodziPozaKonto mierzy tę samą granicę na kolumnach
// widoku oraz odmowę zapisu pod numerem cudzego wiersza — numer wiersza jest
// znany, więc granica nie może stać na jego nieznajomości.
func TestNastawaWidokuNieWychodziPozaKonto(t *testing.T) {
	skladnica, pierwsze, drugie := dwaKonta(t)

	if _, err := skladnica.NastawaPracy(pierwsze, oknoNastawSprawdzianu, nil); err != nil {
		t.Fatalf("nie można założyć wiersza nastaw konta pierwszego: %v", err)
	}
	widokPierwszego, err := skladnica.NastawaWidoku(pierwsze, oknoNastawSprawdzianu, nil)
	if err != nil {
		t.Fatalf("nie można odczytać nastaw widoku konta pierwszego: %v", err)
	}
	widokPierwszego.SkalaProcent = 175
	widokPierwszego.ZnakiFormatowania = true
	if err := skladnica.ZapiszNastaweWidoku(pierwsze, widokPierwszego); err != nil {
		t.Fatalf("nie można zapisać nastaw widoku konta pierwszego: %v", err)
	}

	if _, err := skladnica.NastawaPracy(drugie, oknoNastawSprawdzianu, nil); err != nil {
		t.Fatalf("nie można założyć wiersza nastaw konta drugiego: %v", err)
	}
	widokDrugiego, err := skladnica.NastawaWidoku(drugie, oknoNastawSprawdzianu, nil)
	if err != nil {
		t.Fatalf("nie można odczytać nastaw widoku konta drugiego: %v", err)
	}
	if widokDrugiego.SkalaProcent != 100 {
		t.Errorf("konto drugie widzi skalę %d%% zamiast domyślnych 100%% —"+
			" czyta nastawę konta pierwszego", widokDrugiego.SkalaProcent)
	}
	if widokDrugiego.ZnakiFormatowania {
		t.Error("konto drugie zastało znaki formatowania włączone przez konto pierwsze")
	}

	widokPierwszego.SkalaProcent = 50
	err = skladnica.ZapiszNastaweWidoku(drugie, widokPierwszego)
	if !errors.Is(err, ErrKolizjaWiersza) {
		t.Fatalf("zapis konta drugiego pod numerem wiersza konta pierwszego oddał %v"+
			" zamiast odmowy kolizją", err)
	}
	powtorne, err := skladnica.NastawaWidoku(pierwsze, oknoNastawSprawdzianu, nil)
	if err != nil {
		t.Fatalf("nie można odczytać nastaw widoku konta pierwszego po zapisie drugiego: %v", err)
	}
	if powtorne.SkalaProcent != 175 {
		t.Errorf("zapis konta drugiego dosięgnął skali konta pierwszego: %d%% zamiast 175%%",
			powtorne.SkalaProcent)
	}
}
