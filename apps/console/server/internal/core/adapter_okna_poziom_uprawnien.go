// Odpowiedzialność pliku: sufit trybu uprawnień okna dla komend window.create i window.update wołanych przez model (gniazdo serwera narzędzi). Model może tryb zachować albo obniżyć, nigdy podnieść ponad to, co ma Operator; Operator z okna interfejsu nie ma sufitu.
package core

import (
	"context"
	"strings"

	"danacoconsole/server/internal/protocol"
	"danacoconsole/shared"
)

// poziomyUprawnien porządkuje tryby kontraktu od najostrzejszego do najluźniejszego. Wykaz jest danymi — nowy tryb w kontrakcie to nowa pozycja tutaj. Tryby auto i dontAsk stoją na jednym poziomie: oba uruchamiają bez pytania (tak samo w zgodyTrybow), więc przejście między nimi nie poszerza uprawnień modelu. Tryb bypassPermissions jest najwyższy.
var poziomyUprawnien = map[shared.PermissionMode]int{
	shared.PermissionModePlan:              0,
	shared.PermissionModeManual:            1,
	shared.PermissionModeAcceptEdits:       2,
	shared.PermissionModeAuto:              3,
	shared.PermissionModeDontAsk:           3,
	shared.PermissionModeBypassPermissions: 4,
}

// poziomUprawnien zwraca poziom trybu. Tryb nierozpoznany (na przykład z okna zapisanego przez starszą wersję albo z żądania) liczy się jak ręczny, bo tak normalizuje go rejestr sesji przy zapisie okna.
func poziomUprawnien(tryb shared.PermissionMode) int {
	if poziom, jest := poziomyUprawnien[tryb]; jest {
		return poziom
	}
	return poziomyUprawnien[shared.PermissionModeManual]
}

// sprawdzSufitTrybuModelu odmawia modelowi trybu uprawnień wyższego niż sufit. Wywołanie spoza gniazda serwera narzędzi (Operator z okna interfejsu, rdzeń) przechodzi bez sprawdzenia. Tryb pusty albo nierozpoznany liczy się jak ręczny, bo tak zapisze go rejestr sesji.
func sprawdzSufitTrybuModelu(ctx context.Context, zadany, sufit shared.PermissionMode, skad string) error {
	if !zNarzedzi(ctx) {
		return nil
	}
	if poziomUprawnien(zadany) <= poziomUprawnien(sufit) {
		return nil
	}
	return protocol.JakoError(protocol.NowyBlad(shared.ErrorCodePermissionDenied,
		"model nie podniesie trybu uprawnień okna do `"+string(zadany)+"` — "+skad+
			" stoi na `"+string(sufit)+"`; model może tryb zachować albo obniżyć, a wyższy tryb nadaje Operator w oknie interfejsu"))
}

// trybOknaWolajacego odczytuje tryb okna, w którego imieniu pracuje model (okno z tożsamości gniazda narzędzi). Okno nieznane albo nieprzedstawione daje tryb ręczny, domyślny dla nowego okna: bez wiedzy, czego Operator zezwolił, sufit nie może być wyższy.
func (a *adapterOkien) trybOknaWolajacego(ctx context.Context) shared.PermissionMode {
	idOkna := strings.TrimSpace(tozsamoscZKontekstu(ctx).IdOkna)
	if idOkna == "" || a.nadzorca == nil {
		return shared.PermissionModeManual
	}
	okno, err := a.nadzorca.Rejestr().Okno(idOkna)
	if err != nil {
		return shared.PermissionModeManual
	}
	return okno.TrybUprawnien
}

// sprawdzTrybZalozonegoOkna pilnuje, żeby model zakładał okno w trybie nie wyższym niż okno, z którego pracuje.
func (a *adapterOkien) sprawdzTrybZalozonegoOkna(ctx context.Context, z shared.WindowCreateRequest) error {
	if !zNarzedzi(ctx) {
		return nil
	}
	return sprawdzSufitTrybuModelu(ctx, z.PermissionMode, a.trybOknaWolajacego(ctx), "okno, z którego pracuje model,")
}

// sprawdzTrybZmienianegoOkna pilnuje, żeby model zmieniał tryb okna tylko na niższy albo równy dotychczasowemu. Okno nieznane zostaje bez rozstrzygnięcia: o jego braku powie rejestr przy zmianie.
func (a *adapterOkien) sprawdzTrybZmienianegoOkna(ctx context.Context, z shared.WindowUpdateRequest) error {
	if !zNarzedzi(ctx) || z.PermissionMode == nil || a.nadzorca == nil {
		return nil
	}
	okno, err := a.nadzorca.Rejestr().Okno(z.WindowId)
	if err != nil {
		return nil
	}
	return sprawdzSufitTrybuModelu(ctx, *z.PermissionMode, okno.TrybUprawnien, "to okno")
}
