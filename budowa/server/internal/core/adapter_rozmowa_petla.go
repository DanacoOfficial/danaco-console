// Plik rozstrzyga stronę rozmowy pętli koordynator–wykonawca: jak zacząć
// obieg, który wchodzi do okna koordynatora zwykłą wypowiedzią i rusza tą samą
// drogą co wiadomość uczestnika rozmowy.
package core

import (
	"context"
	"fmt"
	"strings"

	"danacoconsole/server/internal/dane"
	"danacoconsole/server/internal/session"
	"danacoconsole/shared"
)

// RozpocznijObieg podejmuje kolejny obieg koordynatora. Strumień wykonawcy
// wchodzi do okna koordynatora jako wypowiedź, a tura rusza zwykłą drogą Wyslij.
func (a *adapterRozmowy) RozpocznijObieg(o session.Obieg) error {
	_, err := a.Wyslij(a.kontekstObiegu(o), shared.MessageSendRequest{
		WindowId: o.IdKoordynatora,
		Content:  zlecenieObiegu(o),
	})
	return err
}

// kontekstObiegu dokłada konto właściciela okna koordynatora. Obieg rusza z
// pętli, poza żądaniem, a rejestr wydaje kanał modelu wyłącznie kontu, do
// którego kanał należy; bez wskazania tura koordynatora konta młodszego nie
// miałaby czym pójść.
func (a *adapterRozmowy) kontekstObiegu(o session.Obieg) context.Context {
	if a.nadzorca == nil {
		return a.zycie
	}
	okno, err := a.nadzorca.Rejestr().Okno(o.IdKoordynatora)
	if err != nil {
		return a.zycie
	}
	sesja, err := a.nadzorca.Rejestr().Sesja(okno.IdSesji)
	if err != nil || sesja.KontoId == 0 {
		return a.zycie
	}
	return dane.ZKontemOperatora(a.zycie, sesja.KontoId)
}

// zlecenieObiegu składa wypowiedź dla koordynatora ze strumienia wykonawcy.
// Starsza część strumienia jedzie liczbami, nie treścią.
func zlecenieObiegu(o session.Obieg) string {
	var tresc strings.Builder
	fmt.Fprintf(&tresc, "Obieg %d — okno wykonawcy %s zakończyło turę (%s).\n",
		o.Numer, o.IdWykonawcy, o.PowodTury)
	if o.Strumien.Zwiniete.Wpisow > 0 {
		fmt.Fprintf(&tresc, "Starsza część strumienia zwinięta: %d wpisów, %d znaków.\n",
			o.Strumien.Zwiniete.Wpisow, o.Strumien.Zwiniete.Znakow)
	}
	for _, wpis := range o.Strumien.Jawne {
		fmt.Fprintf(&tresc, "[%s] %s\n", wpis.Rodzaj, wpis.Tresc)
	}
	return tresc.String()
}

// powodTury nazywa przyczynę zamknięcia tury przekazywaną koordynatorowi,
// tymi samymi warunkami i w tej samej kolejności, w jakiej stan wiadomości
// poznaje uczestnik rozmowy z jednego zamknięcia zdarzenia.
func powodTury(kontekst context.Context, err error, zamkniecie *zamkniecieTury) string {
	switch {
	case kontekst.Err() != nil:
		return "zatrzymanie tury"
	case err != nil:
		return "błąd tury"
	case zamkniecie != nil && zamkniecie.Blad:
		return "błąd tury"
	default:
		return session.PowodWynik
	}
}
