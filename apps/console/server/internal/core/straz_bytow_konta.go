// Plik pilnuje granicy konta na bytach żywych w pamięci rdzenia: sesji i oknach. Zapytania do bazy
// zawęża warunek konta, ale rejestr sesji stoi obok bazy i oddaje okno każdemu, kto zna jego
// identyfikator, więc komenda z cudzym identyfikatorem okna albo sesji musi zostać odcięta przed
// obsługiwaczem. Tu też ustala się konto połączenia serwera narzędzi modelu, które bramki
// logowania nie przechodzi.
package core

import (
	"context"

	"danacoconsole/server/internal/dane"
	"danacoconsole/server/internal/session"
)

// PrzynaleznoscBytow mówi, do którego konta należą sesja i okno żywe w rejestrze rdzenia.
type PrzynaleznoscBytow interface {
	// KontoSesji oddaje konto właściciela sesji; drugi wynik mówi, czy rejestr sesję zna.
	KontoSesji(ctx context.Context, idSesji string) (int64, bool)
	// KontoOkna oddaje konto właściciela sesji, do której należy okno.
	KontoOkna(ctx context.Context, idOkna string) (int64, bool)
	// KontoZadania oddaje konto, na którym pracuje żądanie: wskazane w kontekście albo konto najstarsze.
	KontoZadania(ctx context.Context) int64
}

// przynaleznoscZRejestru wypełnia PrzynaleznoscBytow rejestrem sesji nadzorcy i wykazem kont.
type przynaleznoscZRejestru struct {
	rejestr *session.Rejestr
	konta   dane.RepozytoriumKontaWlasciciela
}

var _ PrzynaleznoscBytow = przynaleznoscZRejestru{}

// KontoSesji oddaje konto sesji. Sesja bez wskazania konta powstała, gdy kont jeszcze nie było,
// więc należy do konta najstarszego — tak samo rozstrzyga ją warunek konta w bazie.
func (p przynaleznoscZRejestru) KontoSesji(ctx context.Context, idSesji string) (int64, bool) {
	if p.rejestr == nil || idSesji == "" {
		return 0, false
	}
	sesja, err := p.rejestr.Sesja(idSesji)
	if err != nil {
		return 0, false
	}
	if sesja.KontoId != 0 {
		return sesja.KontoId, true
	}
	return kontoZRepozytorium(dane.ZKontemOperatora(ctx, 0), p.konta), true
}

// KontoOkna oddaje konto sesji, do której należy okno.
func (p przynaleznoscZRejestru) KontoOkna(ctx context.Context, idOkna string) (int64, bool) {
	if p.rejestr == nil || idOkna == "" {
		return 0, false
	}
	okno, err := p.rejestr.Okno(idOkna)
	if err != nil {
		return 0, false
	}
	return p.KontoSesji(ctx, okno.IdSesji)
}

// KontoZadania oddaje konto żądania; żądanie bez konta pracuje na koncie najstarszym.
func (p przynaleznoscZRejestru) KontoZadania(ctx context.Context) int64 {
	return kontoZRepozytorium(ctx, p.konta)
}

// ZPrzynaleznosciaBytow wpina rozstrzyganie, czyja jest sesja i czyje okno. Bez niego rdzeń nie
// odcina cudzych identyfikatorów i nie wskazuje konta połączeniu serwera narzędzi.
func (r *Rdzen) ZPrzynaleznosciaBytow(p PrzynaleznoscBytow) *Rdzen {
	r.przynaleznosc = p
	return r
}

// zKontemOknaNarzedzi wskazuje konto połączeniu serwera narzędzi modelu. Takie połączenie bramki
// nie przechodzi — nie ma sesji logowania — ale niesie okno, któremu służy, a okno należy do
// konta Operatora. Bez tego każda komenda modelu konta młodszego pracowałaby na koncie najstarszym.
func (r *Rdzen) zKontemOknaNarzedzi(ctx context.Context) context.Context {
	if r.przynaleznosc == nil || dane.KontoOperatora(ctx) != 0 {
		return ctx
	}
	tozsamosc := tozsamoscZKontekstu(ctx)
	if !tozsamosc.Narzedzia() || tozsamosc.IdOkna == "" {
		return ctx
	}
	konto, znane := r.przynaleznosc.KontoOkna(ctx, tozsamosc.IdOkna)
	if !znane || konto == 0 {
		return ctx
	}
	return dane.ZKontemOperatora(ctx, konto)
}

// cudzyByt mówi, że żądanie wskazuje sesję albo okno należące do innego konta niż jego własne.
func (r *Rdzen) cudzyByt(ctx context.Context, idSesji, idOkna string) bool {
	return bytCudzy(ctx, r.przynaleznosc, idSesji, idOkna)
}

// bytCudzy mówi, że sesja albo okno należy do innego konta niż konto żądania. Byt nieznany
// rejestrowi nie jest cudzy: o jego braku rozstrzyga obsługiwacz. Bez rozstrzygającego, a także
// na instalacji bez kont, nie ma granicy do pilnowania i nic nie jest cudze.
func bytCudzy(ctx context.Context, p PrzynaleznoscBytow, idSesji, idOkna string) bool {
	if p == nil || (idSesji == "" && idOkna == "") {
		return false
	}
	wolajacy := p.KontoZadania(ctx)
	if wolajacy == 0 {
		return false
	}
	if konto, znane := p.KontoSesji(ctx, idSesji); znane && konto != wolajacy {
		return true
	}
	if konto, znane := p.KontoOkna(ctx, idOkna); znane && konto != wolajacy {
		return true
	}
	return false
}

// przynaleznoscBytow składa rozstrzyganie przynależności z rejestru sesji nadzorcy i wykazu kont zestawu repozytoriów.
func (a *adapterNawigacji) przynaleznoscBytow() PrzynaleznoscBytow {
	p := przynaleznoscZRejestru{}
	if a.nadzorca != nil {
		p.rejestr = a.nadzorca.Rejestr()
	}
	if a.zestaw != nil {
		p.konta = a.zestaw.KontoWlasciciela
	}
	return p
}
