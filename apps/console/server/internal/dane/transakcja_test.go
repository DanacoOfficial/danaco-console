package dane

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"danacoconsole/server/internal/store"
)

// Panika w pracy transakcji ma ją wycofać od razu i zwolnić blokadę zapisu,
// także gdy kontekst żyje dalej (pętle tła).
func TestWTransakcji_PanikaWycofujeTransakcje(t *testing.T) {
	baza, err := store.Otworz(filepath.Join(t.TempDir(), "dane.sqlite"))
	if err != nil {
		t.Fatalf("nie można otworzyć bazy: %v", err)
	}
	t.Cleanup(func() { _ = baza.Zamknij() })
	ctx := context.Background()
	if _, err := baza.DB.ExecContext(ctx, `CREATE TABLE proba_paniki (x INTEGER)`); err != nil {
		t.Fatal(err)
	}

	func() {
		defer func() {
			if recover() == nil {
				t.Error("panika powinna dojść do wołającego")
			}
		}()
		_ = wTransakcji(ctx, baza.DB, func(tx *sql.Tx) error {
			if _, err := tx.ExecContext(ctx, `INSERT INTO proba_paniki VALUES (1)`); err != nil {
				return err
			}
			panic("awaria w pracy transakcji")
		})
	}()

	// Blokada zapisu zwolniona: kolejna transakcja przechodzi, a wstawka z
	// paniki nie została zatwierdzona.
	ctxKrotki, anuluj := context.WithTimeout(ctx, 5*time.Second)
	defer anuluj()
	if err := wTransakcji(ctxKrotki, baza.DB, func(tx *sql.Tx) error {
		var ile int
		if err := tx.QueryRowContext(ctxKrotki, `SELECT COUNT(*) FROM proba_paniki`).Scan(&ile); err != nil {
			return err
		}
		if ile != 0 {
			t.Errorf("wstawka z paniki została zatwierdzona (%d wierszy)", ile)
		}
		return nil
	}); err != nil {
		t.Fatalf("kolejna transakcja po panice: %v", err)
	}
}
