package dane

import (
	"context"
	"path/filepath"
	"testing"

	"danacoconsole/server/internal/store"
)

// Zapytanie o automatyki wyzwalane listem czyta wiersz tym samym
// odczytajAutomatyke co reszta repozytorium, więc musi oddać wszystkie jego kolumny.
func TestAutomatykiNaList_CzytaPelnyWierszAutomatyki(t *testing.T) {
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

	polecenia := []string{
		`INSERT INTO automatyka (id, identyfikator_zewnetrzny, nazwa, czynna) VALUES (1, 'au-list', 'Na list', 1)`,
		`INSERT INTO automatyka (id, identyfikator_zewnetrzny, nazwa, czynna) VALUES (2, 'au-inna', 'Inna skrzynka', 1)`,
		`INSERT INTO harmonogram_automatyki (id, identyfikator_zewnetrzny, automatyka_id, cron, strefa_czasowa)
		 VALUES (1, 'ha-1', 1, '', 'UTC'), (2, 'ha-2', 2, '', 'UTC')`,
		`INSERT INTO wyzwalacz_automatyki (harmonogram_id, identyfikator_zewnetrzny, rodzaj, wyrazenie)
		 VALUES (1, 'wy-1', 'mail', 'skrzynka-a'), (2, 'wy-2', 'mail', 'skrzynka-b')`,
	}
	for _, polecenie := range polecenia {
		if _, err := baza.DB.Exec(polecenie); err != nil {
			t.Fatalf("przygotowanie danych: %v", err)
		}
	}
	lista, err := zestaw.Automatyki.(RepozytoriumWyzwalaczyPoczty).AutomatykiNaList(ctx, "skrzynka-a")
	if err != nil {
		t.Fatalf("automatyki na list: %v", err)
	}
	if len(lista) != 1 || lista[0].Kod != "au-list" || lista[0].Nazwa != "Na list" {
		t.Fatalf("oczekiwano jednej automatyki au-list, jest %+v", lista)
	}
}
