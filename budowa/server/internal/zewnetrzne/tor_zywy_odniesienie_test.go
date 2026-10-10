// Porównanie z punktem odniesienia: wyniki transkrypcji i wiedzy policzone na produkcji danaco-server środowiskami
// lokalnymi muszą się zgadzać z wynikami policzonymi na serwerze programów. Próba ruszy, gdy zmienna
// DANACO_PROGRAMY_ODNIESIENIE wskazuje katalog z zapisem punktu odniesienia.
package zewnetrzne

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func wczytajJson(t *testing.T, sciezka string) map[string]any {
	t.Helper()
	tresc, err := os.ReadFile(sciezka)
	if err != nil {
		t.Fatal(err)
	}
	var wynik map[string]any
	if err := json.Unmarshal(tresc, &wynik); err != nil {
		t.Fatalf("%s: %v", sciezka, err)
	}
	return wynik
}

func podobienstwoCosinusowe(a, b []any) float64 {
	var iloczyn, normaA, normaB float64
	for i := range a {
		x, y := a[i].(float64), b[i].(float64)
		iloczyn += x * y
		normaA += x * x
		normaB += y * y
	}
	return iloczyn / math.Sqrt(normaA*normaB)
}

func TestTorZywyZgodnoscZPunktemOdniesienia(t *testing.T) {
	katalog := os.Getenv("DANACO_PROGRAMY_ODNIESIENIE")
	if os.Getenv(ZmiennaSerwerProgramow) == "" || katalog == "" {
		t.Skip("próba wymaga serwera programów i zapisu punktu odniesienia")
	}
	if _, err := WlaczZeSrodowiska(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(WylaczTor)
	z := zywy{t: t, katalog: t.TempDir()}
	wiedza, _ := filepath.Abs("../wiedza")
	pomocnik, _ := filepath.Abs("../../../pomocniki/transkrypcja/transkrypcja.py")

	t.Run("transkrypcja", func(t *testing.T) {
		wynik := z.wolaj("python-mowa", z.katalog, "-X", "utf8", pomocnik, "--plik", filepath.Join(katalog, "mowa.wav"),
			"--model", "small", "--jezyk", "pl", "--katalog-modeli", modeleNaNexusie+"/mowa")
		var nowa map[string]any
		if err := json.Unmarshal(wynik.Wyjscie, &nowa); err != nil {
			t.Fatal(err)
		}
		stara := wczytajJson(t, filepath.Join(katalog, "baza", "transkrypcja.json"))
		t.Logf("produkcja: %v", stara["tekst"])
		t.Logf("serwer programów: %v", nowa["tekst"])
		if nowa["tekst"] != stara["tekst"] || nowa["trwanie_ms"] != stara["trwanie_ms"] {
			t.Errorf("transkrypcja różni się od punktu odniesienia")
		}
	})

	zlecenie := func(nazwa, katalogModeli, skrypt string) map[string]any {
		zlec := wczytajJson(t, filepath.Join(katalog, nazwa))
		zlec["katalogModeli"] = katalogModeli
		tresc, _ := json.Marshal(zlec)
		plik := z.zapisz("nowe-"+nazwa, string(tresc))
		wynik := z.wolaj("python-wiedza", "", "-X", "utf8", filepath.Join(wiedza, skrypt+".py"), plik)
		var odpowiedz map[string]any
		if err := json.Unmarshal(wynik.Wyjscie, &odpowiedz); err != nil || odpowiedz["ok"] != true {
			t.Fatalf("%s: %v %q %q", skrypt, err, wynik.Wyjscie, wynik.Diagnostyka)
		}
		return odpowiedz
	}

	t.Run("osadzenia", func(t *testing.T) {
		nowe := zlecenie("zlecenie-osadzen.json", modeleNaNexusie+"/tekst/bge-m3", "pomocnik_osadzen")
		stare := wczytajJson(t, filepath.Join(katalog, "baza", "osadzenia.json"))
		for i, wektor := range stare["wektory"].([]any) {
			cosinus := podobienstwoCosinusowe(wektor.([]any), nowe["wektory"].([]any)[i].([]any))
			t.Logf("wektor %d: cosinus względem produkcji %.6f", i, cosinus)
			if cosinus < 0.999 {
				t.Errorf("wektor %d odbiega od punktu odniesienia: %.6f", i, cosinus)
			}
		}
	})

	t.Run("przesiew", func(t *testing.T) {
		nowe := zlecenie("zlecenie-przesiewu.json", modeleNaNexusie+"/tekst/bge-reranker-v2-m3", "pomocnik_przesiewu")
		stare := wczytajJson(t, filepath.Join(katalog, "baza", "przesiew.json"))
		for i, ocena := range stare["oceny"].([]any) {
			t.Logf("ocena %d: produkcja %.6f, serwer programów %.6f", i, ocena, nowe["oceny"].([]any)[i])
			if math.Abs(ocena.(float64)-nowe["oceny"].([]any)[i].(float64)) > 0.002 {
				t.Errorf("ocena %d odbiega od punktu odniesienia", i)
			}
		}
	})

	t.Run("oś obrazu", func(t *testing.T) {
		nowe := zlecenie("zlecenie-obrazu.json", modeleNaNexusie+"/obraz/clip-vit-large-patch14", "pomocnik_obrazu")
		stare := wczytajJson(t, filepath.Join(katalog, "baza", "obraz.json"))
		for i, ocena := range stare["oceny"].([]any) {
			t.Logf("ocena %d: produkcja %.6f, serwer programów %.6f", i, ocena, nowe["oceny"].([]any)[i])
			if math.Abs(ocena.(float64)-nowe["oceny"].([]any)[i].(float64)) > 0.002 {
				t.Errorf("ocena %d odbiega od punktu odniesienia", i)
			}
		}
		if len(nowe["pominiete"].([]any)) != len(stare["pominiete"].([]any)) {
			t.Errorf("liczba pominiętych obrazów różni się od punktu odniesienia")
		}
	})
}
