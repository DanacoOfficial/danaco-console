// Plik składa konfigurację serwerów MCP dla jednego okna rozmowy: od wierszy nadań i punktów do
// gotowego tekstu mcpServers, domykając dostęp modelu do maszyn.
package core

import (
	"context"
	"log"
	"sync"

	"danacoconsole/server/internal/dane"
)

// serweryMcpOkna składa konfigurację serwerów MCP z repozytoriów warstwy danych. Dziennik i rejestr
// zgłoszonych braków służą wyłącznie wpisowi serwera narzędzi, powiedzianemu raz na powód.
type serweryMcpOkna struct {
	nadania        dane.RepozytoriumNadan
	punkty         dane.RepozytoriumPunktowDostepu
	okna           dane.RepozytoriumOkien
	dziennik       *log.Logger
	zgloszoneBraki sync.Map
}

// ZDziennikiem wskazuje dziennik rdzenia, do którego idą meldunki o braku
// serwera narzędzi. Bez niego składacz działa tak samo, tylko milczy — dlatego
// jest osobnym krokiem, a nie argumentem konstruktora.
func (m *serweryMcpOkna) ZDziennikiem(dziennik *log.Logger) *serweryMcpOkna {
	if m != nil {
		m.dziennik = dziennik
	}
	return m
}

// noweSerweryMcpOkna wiąże składacz z trzema repozytoriami. Nadanie niesie numery
// wierszy okna i punktu, a rdzeń posługuje się ich identyfikatorami trwałymi.
func noweSerweryMcpOkna(nadania dane.RepozytoriumNadan, punkty dane.RepozytoriumPunktowDostepu,
	okna dane.RepozytoriumOkien) *serweryMcpOkna {

	return &serweryMcpOkna{nadania: nadania, punkty: punkty, okna: okna}
}

// Tekst zwraca konfigurację MCP okna w postaci tekstu JSON. Okno bez nadań
// czynnych daje napis pusty — wywołujący nie zapisuje wtedy pliku i nie podaje
// przełącznika `--mcp-config`.
func (m *serweryMcpOkna) Tekst(ctx context.Context, idOkna string) string {
	nadania := m.nadaniaSerwerowMcp(ctx, idOkna)
	if len(nadania) == 0 {
		return ""
	}
	tekst, err := TekstKonfiguracjiSerweraMcp(nadania)
	if err != nil {
		return ""
	}
	return tekst
}

// nadaniaSerwerowMcp czyta zbiór nadań okna i wiąże każde z jego punktem. Punkty
// rodzaju localDirectory i wpisy wygaszone odsiewa sam generator, więc tutaj
// przechodzi wszystko, co ma wiersz punktu.
func (m *serweryMcpOkna) nadaniaSerwerowMcp(ctx context.Context, idOkna string) []NadanieSerweraMcp {
	if m == nil || m.nadania == nil || m.punkty == nil || m.okna == nil || idOkna == "" {
		return nil
	}
	okno, err := m.okna.PoIdentyfikatorze(ctx, idOkna)
	if err != nil {
		return nil
	}
	wiersze, err := m.nadania.ListaOkna(ctx, okno.ID, true)
	if err != nil {
		return nil
	}
	punkty := map[int64]dane.PunktDostepu{}
	nadania := make([]NadanieSerweraMcp, 0, len(wiersze))
	for _, wiersz := range wiersze {
		punkt, jest := m.punkt(ctx, punkty, wiersz.PunktDostepuID)
		if !jest {
			continue
		}
		nadania = append(nadania, NadanieSerweraMcp{
			Punkt:         punktKontraktu(punkt),
			Nadanie:       nadanieKontraktu(wiersz, punkt.Kod, idOkna),
			ArgumentTrybu: punkt.ArgumentTrybu(wiersz.Tryb),
		})
	}
	return nadania
}

// punkt odczytuje wiersz punktu, korzystając z pamięci podręcznej przebiegu:
// okno bywa związane z kilkoma nadaniami tego samego serwera MCP (odczyt i zapis
// osobno), więc bez niej ten sam wiersz szedłby z bazy wielokrotnie.
func (m *serweryMcpOkna) punkt(ctx context.Context, pamiec map[int64]dane.PunktDostepu,
	punktID int64) (dane.PunktDostepu, bool) {

	if punkt, jest := pamiec[punktID]; jest {
		return punkt, punkt.ID != 0
	}
	punkt, err := m.punkty.Pobierz(ctx, punktID)
	if err != nil {
		pamiec[punktID] = dane.PunktDostepu{}
		return dane.PunktDostepu{}, false
	}
	pamiec[punktID] = punkt
	return punkt, true
}
