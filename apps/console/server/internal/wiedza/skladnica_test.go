package wiedza

import (
	"context"
	"math"
	"testing"
)

func pozycjaSprawdzianu(zakres, kod string, kolejnosc int, tresc string) Pozycja {
	return Pozycja{
		Zakres: zakres, Zrodlo: "plik.md", ZrodloKod: kod, Kolejnosc: kolejnosc,
		Tresc: tresc, Model: "model-a", Wektor: Znormalizuj([]float32{1, 2, 3}),
	}
}

// Zapis odrzucony po skasowaniu starych fragmentów nie może zostawić źródła
// bez ani jednego fragmentu: kasowanie i zapis idą jedną transakcją.
func TestZastapZachowujeStareFragmentyPrzyOdrzuconymZapisie(t *testing.T) {
	skladnica := skladnicaSprawdzianuObrazu(t)
	ctx := context.Background()

	if _, err := skladnica.Zapisz(ctx, []Pozycja{
		pozycjaSprawdzianu("library", "k1", 0, "stary pierwszy"),
		pozycjaSprawdzianu("library", "k1", 1, "stary drugi"),
	}, 1); err != nil {
		t.Fatalf("zapis początkowy: %v", err)
	}

	// Zakres spoza wyliczenia łamie CHECK tabeli dopiero przy drugim wstawieniu.
	_, err := skladnica.Zastap(ctx, "library", "k1", []Pozycja{
		pozycjaSprawdzianu("library", "k1", 0, "nowy pierwszy"),
		pozycjaSprawdzianu("spoza-wyliczenia", "k1", 1, "nowy drugi"),
	}, 2)
	if err == nil {
		t.Fatal("oczekiwano odmowy zapisu pozycji o zakresie spoza wyliczenia")
	}

	pozostale, err := skladnica.Pozycje(ctx, []string{"library"}, "model-a")
	if err != nil {
		t.Fatal(err)
	}
	if len(pozostale) != 2 {
		t.Fatalf("po odrzuconej podmianie zostało %d fragmentów, oczekiwano 2 dotychczasowych", len(pozostale))
	}
	for _, pozycja := range pozostale {
		if pozycja.Tresc != "stary pierwszy" && pozycja.Tresc != "stary drugi" {
			t.Errorf("w składnicy została treść %q zamiast dotychczasowej", pozycja.Tresc)
		}
	}
}

func TestZastapPodmieniaFragmentyZrodla(t *testing.T) {
	skladnica := skladnicaSprawdzianuObrazu(t)
	ctx := context.Background()

	if _, err := skladnica.Zapisz(ctx, []Pozycja{
		pozycjaSprawdzianu("library", "k1", 0, "stary pierwszy"),
		pozycjaSprawdzianu("library", "k1", 1, "stary drugi"),
		pozycjaSprawdzianu("library", "k2", 0, "cudzy"),
	}, 1); err != nil {
		t.Fatal(err)
	}
	ile, err := skladnica.Zastap(ctx, "library", "k1", []Pozycja{
		pozycjaSprawdzianu("library", "k1", 0, "nowy jedyny"),
	}, 2)
	if err != nil || ile != 1 {
		t.Fatalf("podmiana: ile=%d err=%v", ile, err)
	}
	pozycje, err := skladnica.Pozycje(ctx, []string{"library"}, "model-a")
	if err != nil {
		t.Fatal(err)
	}
	tresci := map[string]bool{}
	for _, pozycja := range pozycje {
		tresci[pozycja.Tresc] = true
	}
	if len(pozycje) != 2 || !tresci["nowy jedyny"] || !tresci["cudzy"] {
		t.Fatalf("po podmianie: %+v", pozycje)
	}
}

// Wektor spoza liczb skończonych (uszkodzony wiersz) nie może wejść do wyniku:
// porównanie z NaN nigdy nie jest fałszem, więc przechodziłoby przez próg.
func TestNajblizszePomijaWektoryNieskonczoneIOdczytNaN(t *testing.T) {
	nan := float32(math.NaN())
	zdrowy := Pozycja{Tresc: "zdrowy", Wektor: Znormalizuj([]float32{1, 0})}
	uszkodzony := Pozycja{Tresc: "uszkodzony", Wektor: []float32{nan, nan}}
	trafienia := Najblizsze([]Pozycja{uszkodzony, zdrowy}, Znormalizuj([]float32{1, 0}), 10)
	if len(trafienia) != 1 || trafienia[0].Pozycja.Tresc != "zdrowy" {
		t.Fatalf("trafienia: %+v", trafienia)
	}
	if trafienia := Najblizsze([]Pozycja{zdrowy}, []float32{nan, nan}, 10); len(trafienia) != 0 {
		t.Fatalf("pytanie z NaN dało trafienia: %+v", trafienia)
	}
}
