// Plik rejestruje siedem komend rodziny `aod.*`, obsługujących warstwę overlay stałej
// obecności asystenta przez jeden wspólny port telemetrii, sesji, rozmowy,
// modułu Assistant i katalogu akcji.
package core

import (
	"context"

	"danacoconsole/shared"
)

// OverlayAod jest portem rodziny `aod.*`. Mówi wyłącznie typami
// kontraktu; procesy telemetrii, okna nadzorcy i wiersze katalogu akcji leżą po
// drugiej stronie adaptera.
type OverlayAod interface {
	// StanOverlay obsługuje `aod.status.get`.
	StanOverlay(ctx context.Context, z shared.AodStatusGetRequest) (shared.AodStatusGetResponse, error)
	// KontekstOverlay obsługuje `aod.context.get`.
	KontekstOverlay(ctx context.Context, z shared.AodContextGetRequest) (shared.AodContextGetResponse, error)
	// Podpowiedzi obsługuje `aod.suggestion`.
	Podpowiedzi(ctx context.Context, z shared.AodSuggestionRequest) (shared.AodSuggestionResponse, error)
	// PrzypnijObserwacje obsługuje `aod.observe.attach`.
	PrzypnijObserwacje(ctx context.Context, z shared.AodObserveAttachRequest) (shared.AodObserveAttachResponse, error)
	// OdepnijObserwacje obsługuje `aod.observe.detach`.
	OdepnijObserwacje(ctx context.Context, z shared.AodObserveDetachRequest) (shared.AodObserveDetachResponse, error)
	// PolecenieGlosoweOverlay obsługuje `aod.voice.command`.
	PolecenieGlosoweOverlay(ctx context.Context, z shared.AodVoiceCommandRequest) (shared.AodVoiceCommandResponse, error)

	// WyslijZOverlay obsługuje `aod.chat.send` i oddaje przyjętą wiadomość obok
	// odpowiedzi kontraktu.
	WyslijZOverlay(ctx context.Context,
		z shared.AodChatSendRequest) (shared.AodChatSendResponse, shared.Message, error)

	// WyciszeniaOverlay obsługuje `aod.mute.get`.
	WyciszeniaOverlay(ctx context.Context,
		z shared.AodMuteGetRequest) (shared.AodMuteGetResponse, error)
	// PrzestawWyciszenieOverlay obsługuje `aod.mute.set` — jedna komenda ustawia
	// i znosi wyciszenie.
	PrzestawWyciszenieOverlay(ctx context.Context,
		z shared.AodMuteSetRequest) (shared.AodMuteSetResponse, shared.AodMute, error)
	// ZglosSygnalOverlay obsługuje `aod.signal.report`.
	ZglosSygnalOverlay(ctx context.Context,
		z shared.AodSignalReportRequest) (shared.AodSignalReportResponse, error)
	// SygnalyOverlay obsługuje `aod.signal.list`.
	SygnalyOverlay(ctx context.Context,
		z shared.AodSignalListRequest) (shared.AodSignalListResponse, error)
}

// Adapter wypełnia port w całości. Gdyby port i adapter się rozjechały,
// kompilacja stanie tutaj, a nie dopiero na martwej komendzie u Operatora.
var _ OverlayAod = (*adapterOverlayAod)(nil)

// zarejestrujOverlayAod wpina siedem komend rodziny `aod.*` w router, wiążąc
// każdą z metodą portu OverlayAod.
func zarejestrujOverlayAod(r *Rejestr, n OverlayAod, e *emiter) {
	if r == nil || n == nil {
		return
	}

	r.Zarejestruj(shared.CommandAodStatusGet, obsluz(n.StanOverlay))
	r.Zarejestruj(shared.CommandAodContextGet, obsluz(n.KontekstOverlay))
	r.Zarejestruj(shared.CommandAodSuggestion, obsluz(n.Podpowiedzi))
	r.Zarejestruj(shared.CommandAodObserveAttach, obsluz(n.PrzypnijObserwacje))
	r.Zarejestruj(shared.CommandAodObserveDetach, obsluz(n.OdepnijObserwacje))
	r.Zarejestruj(shared.CommandAodVoiceCommand, obsluz(n.PolecenieGlosoweOverlay))

	r.Zarejestruj(shared.CommandAodChatSend,
		obsluz(func(ctx context.Context, z shared.AodChatSendRequest) (shared.AodChatSendResponse, error) {
			odpowiedz, wiadomosc, err := n.WyslijZOverlay(ctx, z)
			if err == nil {
				e.wiadomosc(ctx, shared.ChangeKindCreated, wiadomosc)
			}
			return odpowiedz, err
		}))

	r.Zarejestruj(shared.CommandAodMuteGet, obsluz(n.WyciszeniaOverlay))
	r.Zarejestruj(shared.CommandAodSignalReport, obsluz(n.ZglosSygnalOverlay))
	r.Zarejestruj(shared.CommandAodSignalList, obsluz(n.SygnalyOverlay))

	r.Zarejestruj(shared.CommandAodMuteSet,
		obsluz(func(ctx context.Context, z shared.AodMuteSetRequest) (shared.AodMuteSetResponse, error) {
			odpowiedz, wyciszenie, err := n.PrzestawWyciszenieOverlay(ctx, z)
			// Rozgłoszenie odróżnia zdarzenie realne od powtórzonego bez zmiany,
			// zapobiegając rozjazdowi powłok.
			if err == nil && odpowiedz.Changed {
				e.wyciszenieOverlay(ctx, rodzajZmianyWyciszenia(z.Muted), wyciszenie, odpowiedz.Mutes)
			}
			return odpowiedz, err
		}))
}

// rodzajZmianyWyciszenia rozstrzyga, czy wyciszenie powstało, czy zniknęło.
// Rozstrzyga to samo żądanie: `muted` równe prawdzie wycisza, równe fałszowi
// wyciszenie znosi.
func rodzajZmianyWyciszenia(wyciszone bool) shared.ChangeKind {
	if wyciszone {
		return shared.ChangeKindCreated
	}
	return shared.ChangeKindDeleted
}

// wyciszenieOverlay rozgłasza `aod.mute.changed`. Zdarzenie idzie bez wskazania
// sesji, bo wyciszenie obowiązuje wszystkie powłoki Operatora, a nie kartę,
// z której przyszło — po to jest bytem rdzenia.
func (e *emiter) wyciszenieOverlay(ctx context.Context, zmiana shared.ChangeKind, wyciszenie shared.AodMute,
	wykaz []shared.AodMute) {

	e.wyslijDoKonta(ctx, shared.EventAodMuteChanged, "", shared.AodMuteChangedEvent{
		Change: zmiana,
		Mute:   wyciszenie,
		Mutes:  wykaz,
	})
}
