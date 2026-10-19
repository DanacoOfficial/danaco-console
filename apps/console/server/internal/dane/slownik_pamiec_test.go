package dane

import (
	"context"
	"path/filepath"
	"testing"

	"danacoconsole/server/internal/store"
)

// Wpis pamięci tłumaczeń przeżywa panel, z którego powstał (klucz obcy zeruje
// panel_id przy jego usunięciu, a import pamięci wpisów w ogóle nie wiąże z panelem),
// więc podpowiedzi muszą czytać także wiersze bez panelu.
func TestPodpowiedzi_CzytajaWpisBezPanelu(t *testing.T) {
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

	if _, err := baza.DB.Exec(`INSERT INTO pamiec_tlumaczen
		(identyfikator_zewnetrzny, panel_id, jezyk, segment_zrodlowy, segment_docelowy, utworzono, zaktualizowano)
		VALUES ('pt-bez-panelu', NULL, 'en', 'dzień dobry', 'good morning', 1, 1)`); err != nil {
		t.Fatalf("przygotowanie wpisu: %v", err)
	}
	wpisy, err := zestaw.Tlumaczenia.Podpowiedzi(ctx, "en", "dzień", 5)
	if err != nil {
		t.Fatalf("podpowiedzi: %v", err)
	}
	if len(wpisy) != 1 || wpisy[0].SegmentDocelowy != "good morning" || wpisy[0].PanelID != 0 {
		t.Fatalf("oczekiwano wpisu bez panelu, jest %+v", wpisy)
	}
}
