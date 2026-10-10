// Próba na żywo silników wskaźnika znaczenia przez tor programów, na ustawieniach domyślnych: osadzenia, przesiew
// i oś obrazu. Bez zmiennej DANACO_PROGRAMY_MCP próba się pomija.
package wiedza

import (
	"context"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"danacoconsole/server/internal/session"
	"danacoconsole/server/internal/zewnetrzne"
)

func zapiszKwadrat(t *testing.T, sciezka string, kolor color.RGBA) {
	t.Helper()
	rysunek := image.NewRGBA(image.Rect(0, 0, 224, 224))
	for x := 0; x < 224; x++ {
		for y := 0; y < 224; y++ {
			rysunek.Set(x, y, kolor)
		}
	}
	plik, err := os.Create(sciezka)
	if err != nil {
		t.Fatal(err)
	}
	defer plik.Close()
	if err := png.Encode(plik, rysunek); err != nil {
		t.Fatal(err)
	}
}

func TestSilnikiWiedzyNaSerwerzeProgramow(t *testing.T) {
	if os.Getenv(zewnetrzne.ZmiennaSerwerProgramow) == "" {
		t.Skip("próba na żywo wymaga serwera programów")
	}
	if _, err := zewnetrzne.WlaczZeSrodowiska(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(zewnetrzne.WylaczTor)
	katalog := t.TempDir()
	okno, zasady, obszar := session.Okno{}, session.Zasady{}, session.Obszar{}

	t.Run("osadzenia", func(t *testing.T) {
		silnik := NowySilnik(nil, katalog)
		wektory, err := silnik.Osadz(context.Background(), okno, zasady, obszar,
			[]string{"Faktury wystawiamy w ciągu siedmiu dni.", "Kot siedzi na parapecie."}, 10*time.Minute)
		if err != nil || len(wektory) != 2 || len(wektory[0]) != 1024 {
			t.Fatalf("osadzenia: %v, %d wektorów", err, len(wektory))
		}
	})

	t.Run("przesiew", func(t *testing.T) {
		silnik := NowySilnikPrzesiewu(nil, katalog)
		oceny, err := silnik.Przesiej(context.Background(), okno, zasady, obszar, "Kiedy wystawiacie faktury?",
			[]string{"Faktury wystawiamy w ciągu siedmiu dni.", "Kot siedzi na parapecie."}, 10*time.Minute)
		if err != nil || len(oceny) != 2 || oceny[0] < 0.9 || oceny[1] > 0.1 {
			t.Fatalf("przesiew: %v %v", err, oceny)
		}
	})

	t.Run("oś obrazu", func(t *testing.T) {
		czerwony, niebieski := filepath.Join(katalog, "czerwony.png"), filepath.Join(katalog, "niebieski.png")
		zapiszKwadrat(t, czerwony, color.RGBA{255, 0, 0, 255})
		zapiszKwadrat(t, niebieski, color.RGBA{0, 0, 255, 255})
		silnik := NowySilnikObrazu(nil, katalog)
		oceny, pominiete, err := silnik.Dopasuj(context.Background(), okno, zasady, obszar, "a red square",
			[]string{czerwony, niebieski, filepath.Join(katalog, "nie-ma.png")}, 10*time.Minute)
		if err != nil || len(oceny) != 3 || oceny[0] <= oceny[1] {
			t.Fatalf("oś obrazu: %v %v", err, oceny)
		}
		if len(pominiete) != 1 || pominiete[0].Obraz != filepath.Join(katalog, "nie-ma.png") {
			t.Fatalf("pominięty obraz: %+v", pominiete)
		}
	})
}
