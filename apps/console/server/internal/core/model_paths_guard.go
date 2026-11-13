// Odpowiedzialność pliku: izolacja plików okna wobec komend modelu, które czytają plik spod ścieżki z żądania (sourcePath i pokrewne). Model nie sięga wtedy poza własny katalog okna i korzenie jego nadań, o ile okno ma włączony punkt izolacji „pliki”. Operator z okna interfejsu i okno bez tego punktu pracują bez zmian.
package core

import (
	"context"
	"encoding/json"
	"strings"

	"danacoconsole/server/internal/dane"
	"danacoconsole/server/internal/konfig"
	"danacoconsole/server/internal/protocol"
	"danacoconsole/server/internal/session"
	"danacoconsole/shared"
)

// poleSciezki nazywa pole żądania, w którym model wskazuje plik do odczytu na maszynie serwera.
type poleSciezki struct {
	// Nazwa pola w ładunku żądania.
	Nazwa string
	// Lista mówi, że pole niesie tablicę ścieżek, a nie jedną.
	Lista bool
}

var (
	polaSourcePath = []poleSciezki{{Nazwa: "sourcePath"}}
	polaPath       = []poleSciezki{{Nazwa: "path"}}
)

// sciezkiOdczytuModelu wykazuje komendy czytające plik spod ścieżki z żądania. Wykaz jest danymi — nowa komenda czytająca ścieżkę to nowa pozycja tutaj, a nie nowa gałąź warunku. Komendy archive.pack i archive.unpack pracują wyłącznie w katalogu okna już same (sciezkaWzgledemKatalogu), więc ich tu nie ma; ścieżki wynikowe (eksport) leżą poza tym wykazem.
var sciezkiOdczytuModelu = map[shared.MessageType][]poleSciezki{
	shared.CommandLibraryFileUpload:           polaSourcePath,
	shared.CommandLibraryVersionAdd:           polaSourcePath,
	shared.CommandDesignAssetUpload:           polaSourcePath,
	shared.CommandImageInspect:                polaSourcePath,
	shared.CommandImageTransform:              polaSourcePath,
	shared.CommandImageAdjust:                 polaSourcePath,
	shared.CommandImageConvert:                polaSourcePath,
	shared.CommandImageUpscale:                polaSourcePath,
	shared.CommandImageBackgroundRemove:       polaSourcePath,
	shared.CommandImageVectorize:              polaSourcePath,
	shared.CommandImageLayersSplit:            polaSourcePath,
	shared.CommandMediaInspect:                polaSourcePath,
	shared.CommandMediaTranscode:              polaSourcePath,
	shared.CommandDocumentConvert:             polaSourcePath,
	shared.CommandDocumentTextExtract:         polaSourcePath,
	shared.CommandResearchSourceImport:        polaSourcePath,
	shared.CommandResearchSourceAttachmentAdd: polaSourcePath,
	shared.CommandResearchSourceTranscribe:    polaSourcePath,
	shared.CommandStudioObjectInsert:          polaPath,
	shared.CommandStudioDocumentImportFile:    polaPath,
	shared.CommandStudioDocumentImportPdf:     polaPath,
	shared.CommandStudioDocumentImageImport:   polaPath,
	shared.CommandStudioTemplateImport:        polaPath,
	shared.CommandStudioIngestQueueAdd:        {{Nazwa: "sourcePaths", Lista: true}, {Nazwa: "archivePath"}},
	shared.CommandTranslateMemoryImport:       polaPath,
	shared.CommandTranslateDocumentLoad:       polaPath,
	shared.CommandTranslateResourceImport:     polaPath,
	shared.CommandTranslateXliffImport:        polaPath,
	shared.CommandTranslateSubtitleImport:     polaPath,
	shared.CommandTranslateHandoffReceive:     polaPath,
	shared.CommandTerminalKeyImport:           polaPath,
}

// GuardSciezekModelu rozstrzyga, czy model może czytać plik spod ścieżki z żądania w oknie o podanym identyfikatorze.
type GuardSciezekModelu interface {
	// SprawdzOdczyt zwraca odmowę, gdy okno ma włączoną izolację plików, a ścieżka leży poza jego obszarem; nil oznacza odczyt dozwolony.
	SprawdzOdczyt(ctx context.Context, idOkna, sciezka string) error
}

// ZeGuardSciezekModelu wpina mechanizm guard ścieżek z żądań modelu. Bez niej komendy modelu czytają ścieżki jak przed wprowadzeniem izolacji plików.
func (r *Rdzen) ZeGuardSciezekModelu(s GuardSciezekModelu) *Rdzen {
	r.sciezki = s
	return r
}

// odmowaSciezki sprawdza ścieżki odczytu z żądania modelu. Wywołanie spoza gniazda serwera narzędzi (Operator z okna interfejsu, rdzeń) i komenda spoza wykazu przechodzą bez sprawdzenia. Okno rozstrzyga tożsamość gniazda, a dopiero bez niej zasięg żądania: zasięg wpisuje model, więc nie może wskazać okna bez izolacji, gdy gniazdo zna swoje.
func (r *Rdzen) odmowaSciezki(ctx context.Context, z protocol.Request) *protocol.Blad {
	if r == nil || r.sciezki == nil || !zNarzedzi(ctx) {
		return nil
	}
	pola, jest := sciezkiOdczytuModelu[z.Komenda]
	if !jest {
		return nil
	}
	idOkna := strings.TrimSpace(tozsamoscZKontekstu(ctx).IdOkna)
	if idOkna == "" {
		idOkna = strings.TrimSpace(z.Zasieg.Okno)
	}
	for _, sciezka := range sciezkiZLadunku(z.Ladunek, pola) {
		if err := r.sciezki.SprawdzOdczyt(ctx, idOkna, sciezka); err != nil {
			blad := protocol.BladZeZrodla(shared.ErrorCodePermissionDenied, err)
			return &blad
		}
	}
	return nil
}

// sciezkiZLadunku wyjmuje z ładunku niepuste ścieżki z podanych pól. Pole nieobecne, puste albo innego kształtu niczego nie wnosi: o jego poprawności rozstrzyga obsługiwacz.
func sciezkiZLadunku(ladunek json.RawMessage, pola []poleSciezki) []string {
	if len(ladunek) == 0 {
		return nil
	}
	var obiekt map[string]json.RawMessage
	if json.Unmarshal(ladunek, &obiekt) != nil {
		return nil
	}
	var sciezki []string
	for _, pole := range pola {
		surowe, jest := obiekt[pole.Nazwa]
		if !jest {
			continue
		}
		if pole.Lista {
			var lista []string
			if json.Unmarshal(surowe, &lista) == nil {
				sciezki = append(sciezki, lista...)
			}
			continue
		}
		var jedna string
		if json.Unmarshal(surowe, &jedna) == nil {
			sciezki = append(sciezki, jedna)
		}
	}
	wynik := sciezki[:0]
	for _, sciezka := range sciezki {
		if strings.TrimSpace(sciezka) != "" {
			wynik = append(wynik, strings.TrimSpace(sciezka))
		}
	}
	return wynik
}

// oknoSesjiRejestru oddaje okno z rejestru sesji; błąd znaczy okno nieznane.
type oknoSesjiRejestru interface {
	Okno(id string) (session.Okno, error)
}

// izolacjaSciezekModelu składa mechanizm guard plików okna (własny katalog i korzenie nadań) i pyta ją o ścieżkę z żądania modelu.
type izolacjaSciezekModelu struct {
	rozstrzygacz *konfig.Rozstrzygacz
	katalog      *KatalogRoboczy
	okna         oknoSesjiRejestru
	serweryMcp   *serweryMcpOkna
}

// nowaIzolacjaSciezekModelu wiąże mechanizm guard ścieżek z rozstrzygaczem zasad izolacji, katalogiem roboczym, rejestrem okien i nadaniami serwerów MCP. Brak któregokolwiek składnika zawęża obszar okna, ale nie wyłącza egzekwowania: o jego włączeniu rozstrzyga sama polityka.
func nowaIzolacjaSciezekModelu(rozstrzygacz *konfig.Rozstrzygacz, katalog *KatalogRoboczy,
	okna oknoSesjiRejestru, serweryMcp *serweryMcpOkna) *izolacjaSciezekModelu {

	return &izolacjaSciezekModelu{rozstrzygacz: rozstrzygacz, katalog: katalog, okna: okna, serweryMcp: serweryMcp}
}

// SprawdzOdczyt odrzuca ścieżkę spoza obszaru okna, gdy okno ma włączony punkt izolacji „pliki”; przy wyłączonym nie ogranicza niczego.
func (s *izolacjaSciezekModelu) SprawdzOdczyt(ctx context.Context, idOkna, sciezka string) error {
	if s == nil || s.rozstrzygacz == nil {
		return nil
	}
	kontekst := konfig.Kontekst{Okno: idOkna, KontoOperatora: dane.KontoOperatora(ctx)}
	idSesji := ""
	if idOkna != "" && s.okna != nil {
		if okno, err := s.okna.Okno(idOkna); err == nil {
			idSesji = okno.IdSesji
			kontekst.KartaSesji = idSesji
		}
	}
	zasady := ZasadyIzolacji(s.rozstrzygacz, kontekst)
	if !zasady.Pliki {
		return nil
	}
	katalogOkna := ""
	if idSesji != "" {
		katalogOkna = ObszarOkna(s.katalog.Ustal(kontekst, idSesji), idOkna).KatalogRoboczy
	}
	guard := nowyGuardPlikow(zasady, katalogOkna, s.serweryMcp.nadaniaSerwerowMcp(ctx, idOkna))
	if err := guard.sprawdzOdczyt(sciezka); err != nil {
		return protocol.JakoError(protocol.NowyBlad(shared.ErrorCodePermissionDenied,
			"okno ma włączony punkt izolacji „pliki”, więc model nie czyta spod ścieżki żądania: "+err.Error()))
	}
	return nil
}
