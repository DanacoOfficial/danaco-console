package core

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"danacoconsole/server/internal/transport"
	"danacoconsole/shared"
)

func TestSciezkaWObszarzeDeveloperaOdmawiaPrzezDowiazanie(t *testing.T) {
	korzen := t.TempDir()
	poza := t.TempDir()
	if err := os.Symlink(poza, filepath.Join(korzen, "ln")); err != nil {
		t.Skipf("dowiązania symboliczne niedostępne: %v", err)
	}
	if err := os.WriteFile(filepath.Join(korzen, "swoj.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	for _, wskazanie := range []string{"ln/a/b.txt", "ln/plik.txt", filepath.Join(korzen, "ln", "x")} {
		if _, err := sciezkaWObszarze([]string{korzen}, wskazanie, nil); err == nil {
			t.Errorf("ścieżka %q przez dowiązanie została dopuszczona", wskazanie)
		}
	}
	for _, wskazanie := range []string{"swoj.txt", "nowy/katalog/plik.txt"} {
		if _, err := sciezkaWObszarze([]string{korzen}, wskazanie, nil); err != nil {
			t.Errorf("ścieżka %q wewnątrz korzenia odrzucona: %v", wskazanie, err)
		}
	}
}

func TestInicjatorZGniazdaNarzedziJestZawszeModelem(t *testing.T) {
	operator := shared.ProcessInitiator(shared.ProcessInitiatorOperator)
	narzedzia := zPolaczeniem(context.Background(), transport.Tozsamosc{
		IdPolaczenia: "g1", Rodzaj: transport.RodzajNarzedzi, PoswiadczenieSprawdzone: true,
	})
	if got := inicjatorZadania(narzedzia, nil); got != shared.ProcessInitiatorModel {
		t.Errorf("pominięte pole: %q, oczekiwano model", got)
	}
	if got := inicjatorZadania(narzedzia, &operator); got != shared.ProcessInitiatorModel {
		t.Errorf("podane operator: %q, oczekiwano model", got)
	}
	if err := sprawdzUprawnienie(shared.PermissionModeManual, inicjatorZKontekstu(narzedzia)); err == nil {
		t.Error("model w trybie ręcznym powinien dostać odmowę")
	}

	// Rodzaj bez sprawdzonego poświadczenia nie nadaje niczego.
	podszyty := zPolaczeniem(context.Background(), transport.Tozsamosc{
		IdPolaczenia: "g2", Rodzaj: transport.RodzajNarzedzi,
	})
	if got := inicjatorZadania(podszyty, nil); got != shared.ProcessInitiatorOperator {
		t.Errorf("gniazdo bez poświadczenia: %q, oczekiwano operator", got)
	}
	if got := inicjatorZadania(context.Background(), nil); got != shared.ProcessInitiatorOperator {
		t.Errorf("wywołanie wewnętrzne: %q, oczekiwano operator", got)
	}
}
