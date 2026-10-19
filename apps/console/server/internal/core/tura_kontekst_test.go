package core

import (
	"context"
	"testing"
	"time"

	"danacoconsole/shared"
)

// TestTuraRozmowyOdwolujeSwojKontekst mierzy skutek: po zakończeniu tury jej kontekst jest
// odwołany. Kontekst tury wisi na kontekście życia rdzenia, który trzyma każde dziecko do własnego
// zamknięcia, więc tura niewykreślająca się z niego zostawiałaby wpis na każdą wiadomość.
func TestTuraRozmowyOdwolujeSwojKontekst(t *testing.T) {
	s := noweStanowiskoTuryKoordynatora(t, false)

	zycie, zakoncz := context.WithCancel(context.Background())
	defer zakoncz()
	kontekst, anuluj := context.WithCancel(zycie)
	bieg := s.rozmowa.zajmijBieg(s.koordynator.Id, anuluj)
	if bieg == nil {
		t.Fatal("okno koordynatora nie przyjęło tury")
	}

	pytanie := shared.Message{
		Id: "msg-kontekst-pyt", WindowId: s.koordynator.Id, SessionId: s.koordynator.IdSesji,
		Role: shared.MessageRoleUser, Status: shared.MessageStatusComplete,
		CreatedAt: time.Now().UnixMilli(),
	}
	odpowiedz := shared.Message{
		Id: "msg-kontekst-odp", WindowId: s.koordynator.Id, SessionId: s.koordynator.IdSesji,
		Role: shared.MessageRoleAssistant, Status: shared.MessageStatusStreaming,
		CreatedAt: time.Now().UnixMilli(),
	}
	s.rozmowa.prowadzTure(kontekst, s.koordynator, pytanie, odpowiedz, "zad-kontekst", bieg)

	if kontekst.Err() == nil {
		t.Error("kontekst tury po jej zakończeniu nie został odwołany — wpis zostaje w kontekście życia rdzenia")
	}
	if zycie.Err() != nil {
		t.Error("odwołanie kontekstu tury zamknęło kontekst życia")
	}
}
