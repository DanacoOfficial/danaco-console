// Plik doprowadza tożsamość modelu do zapytania kanału, gdzie domyka się
// łańcuch od katalogu przez składacz aż po przełącznik systemowego polecenia
// procesu.
package core

import (
	"context"
	"strings"

	"danacoconsole/server/internal/models"
	"danacoconsole/server/internal/session"
	"danacoconsole/shared"
)

// ZTozsamoscia wpina port zasad i tożsamości modelu. Bez niego zapytanie kanału
// idzie z pustą warstwą overlay, a kanał rusza z samą powłoką programu.
func (a *adapterRozmowy) ZTozsamoscia(t Tozsamosc) *adapterRozmowy {
	a.tozsamosc = t
	return a
}

// ZAgentami wpina źródło tożsamości ekspertów. Bez niego okno ze wskazanym
// ekspertem pracuje na samej osi modelu. To jedyne wejście tożsamości eksperta
// do tury.
func (a *adapterRozmowy) ZAgentami(z ZrodloTozsamosciAgenta) *adapterRozmowy {
	a.agenci = z
	return a
}

// overlayOkna liczy warstwę overlay obowiązującą okna rozmowy: oś modelu i oś konta
// bierze wskazanie okna, a błąd odczytu daje pustą warstwę overlay, nie zerwanie
// tury.
func (a *adapterRozmowy) overlayOkna(ctx context.Context, okno session.Okno) models.Overlay {
	if a == nil || okno.Id == "" {
		return models.Overlay{}
	}
	overlay := models.Overlay{}
	if a.tozsamosc != nil {
		idOkna := okno.Id
		wynik, err := a.tozsamosc.Obowiazujaca(ctx,
			shared.IdentityEffectiveGetRequest{WindowId: &idOkna})
		if err == nil {
			overlay = overlayZapytania(wynik)
		}
	}
	return overlayZAgentem(overlay, a.tozsamoscAgenta(ctx, okno))
}

// tozsamoscAgenta zwraca tożsamość eksperta wskazanego przez okno rozmowy,
// potrzebną do wyliczenia warstwy overlay.
func (a *adapterRozmowy) tozsamoscAgenta(ctx context.Context, okno session.Okno) TozsamoscAgenta {
	if a == nil {
		return TozsamoscAgenta{}
	}
	return tozsamoscAgentaOkna(ctx, a.agenci, okno.Agent)
}

// uzupelnijAgenta nakłada na zapytanie nastawy procesu wnoszone przez eksperta:
// model, ustawienia i serwery MCP, w tej samej funkcji i kolejności co warstwa overlay
// promptu.
func (a *adapterRozmowy) uzupelnijAgenta(ctx context.Context, okno session.Okno,
	zapytanie *models.Zapytanie) {

	nastawyAgenta(zapytanie, a.tozsamoscAgenta(ctx, okno))
}

// overlayZapytania przekłada warstwę overlay obowiązującą na trzy warstwy zapytania
// kanału, tak aby prompt złożony tutaj był tym samym ciągiem bajtów co prompt
// składacza.
func overlayZapytania(wynik shared.IdentityEffectiveGetResponse) models.Overlay {
	warstwy := map[shared.IdentityLayer][]string{}
	for _, warstwa := range wynik.Layers {
		if strings.TrimSpace(warstwa.Content) == "" {
			continue
		}
		warstwy[warstwa.Layer] = append(warstwy[warstwa.Layer], warstwa.Content)
	}
	return models.Overlay{
		Konstytucja: strings.Join(warstwy[shared.IdentityLayerConstitution], spoinaWarstw),
		ProfilRoli:  strings.Join(warstwy[shared.IdentityLayerProfile], spoinaWarstw),
		Ekspertyza:  strings.Join(warstwy[shared.IdentityLayerExpertise], spoinaWarstw),
		Tryb:        OverlayInjection(wynik).Tryb,
	}
}
