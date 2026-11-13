package core

import (
	"context"
	"testing"

	"danacoconsole/server/internal/protocol"
	"danacoconsole/server/internal/session"
	"danacoconsole/server/internal/transport"
	"danacoconsole/shared"
)

// kontekstModeluOkna to kontekst gniazda serwera narzędzi modelu pracującego w oknie o podanym identyfikatorze.
func kontekstModeluOkna(idOkna string) context.Context {
	return context.WithValue(context.Background(), kluczPolaczenia, transport.Tozsamosc{
		IdPolaczenia: "g", Rodzaj: transport.RodzajNarzedzi, PoswiadczenieSprawdzone: true, IdOkna: idOkna,
	})
}

func zalozOknoWTrybie(t *testing.T, a *adapterOkien, idSesji string, tryb shared.PermissionMode) session.Okno {
	t.Helper()
	okno, err := a.nadzorca.OtworzOkno(idSesji, session.Ustawienia{Modul: "communication", TrybUprawnien: tryb})
	if err != nil {
		t.Fatalf("założenie okna w trybie %q: %v", tryb, err)
	}
	return okno
}

func oczekujOdmowyUprawnien(t *testing.T, err error, opis string) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s: oczekiwano odmowy permission_denied, jest sukces", opis)
	}
	if kod := protocol.BladZeZrodla(shared.ErrorCodeInternalError, err).Code; kod != shared.ErrorCodePermissionDenied {
		t.Fatalf("%s: oczekiwano permission_denied, jest %q (%v)", opis, kod, err)
	}
}

func zadanieZalozeniaOkna(idSesji string, tryb shared.PermissionMode) shared.WindowCreateRequest {
	return shared.WindowCreateRequest{
		SessionId: idSesji, ModuleId: "communication", ModelChannelId: "kanal",
		WorkingDirs: []string{}, ExecutionEnv: shared.ExecutionEnvLocal,
		PermissionMode: tryb, WindowRole: shared.WindowRoleStandalone,
	}
}

// TestModelNieZakladaOknaWyzszymTrybemNizSwoje: okno założone przez model dostaje tryb co najwyżej równy trybowi okna, z którego model pracuje; Operator z interfejsu zakłada okno w dowolnym trybie.
func TestModelNieZakladaOknaWyzszymTrybemNizSwoje(t *testing.T) {
	a := nowyAdapterOkien(session.NowyNadzorca())
	sesja := a.nadzorca.Rejestr().ZalozSesje("sufit trybu", "", 0)
	wolajace := zalozOknoWTrybie(t, a, sesja.Id, shared.PermissionModeAcceptEdits)
	ctxModelu := kontekstModeluOkna(wolajace.Id)

	for _, wyzszy := range []shared.PermissionMode{
		shared.PermissionModeAuto, shared.PermissionModeDontAsk, shared.PermissionModeBypassPermissions,
	} {
		_, err := a.Utworz(ctxModelu, zadanieZalozeniaOkna(sesja.Id, wyzszy))
		oczekujOdmowyUprawnien(t, err, "model zakłada okno w trybie "+string(wyzszy)+" z okna acceptEdits")
	}
	if okna, _ := a.nadzorca.Rejestr().OknaSesji(sesja.Id); len(okna) != 1 {
		t.Fatalf("odmowa zostawiła w sesji %d okien, miało zostać 1 (wywołujące)", len(okna))
	}

	for _, dozwolony := range []shared.PermissionMode{
		shared.PermissionModePlan, shared.PermissionModeManual, shared.PermissionModeAcceptEdits,
	} {
		odp, err := a.Utworz(ctxModelu, zadanieZalozeniaOkna(sesja.Id, dozwolony))
		if err != nil {
			t.Fatalf("model zakłada okno w trybie %q (nie wyższym od swojego): %v", dozwolony, err)
		}
		if odp.Window.PermissionMode != dozwolony {
			t.Errorf("okno założone przez model ma tryb %q, miało %q", odp.Window.PermissionMode, dozwolony)
		}
	}

	// Operator z okna interfejsu (bez poświadczenia narzędzi) nie ma sufitu.
	odp, err := a.Utworz(context.Background(), zadanieZalozeniaOkna(sesja.Id, shared.PermissionModeBypassPermissions))
	if err != nil {
		t.Fatalf("Operator zakłada okno w trybie bypassPermissions: %v", err)
	}
	if odp.Window.PermissionMode != shared.PermissionModeBypassPermissions {
		t.Errorf("okno Operatora ma tryb %q, miało bypassPermissions", odp.Window.PermissionMode)
	}
}

// TestModelBezOknaWolajacegoZakladaTylkoTrybReczny: gniazdo narzędzi bez rozpoznanego okna nie dowodzi, na co Operator zezwolił, więc sufit to tryb ręczny.
func TestModelBezOknaWolajacegoZakladaTylkoTrybReczny(t *testing.T) {
	a := nowyAdapterOkien(session.NowyNadzorca())
	sesja := a.nadzorca.Rejestr().ZalozSesje("sufit trybu", "", 0)

	for _, ctx := range []context.Context{kontekstModeluOkna(""), kontekstModeluOkna("okno-nieznane")} {
		_, err := a.Utworz(ctx, zadanieZalozeniaOkna(sesja.Id, shared.PermissionModeBypassPermissions))
		oczekujOdmowyUprawnien(t, err, "model bez okna wywołującego zakłada bypassPermissions")
		if _, err := a.Utworz(ctx, zadanieZalozeniaOkna(sesja.Id, shared.PermissionModeManual)); err != nil {
			t.Fatalf("model bez okna wywołującego zakłada okno ręczne: %v", err)
		}
	}
}

// TestModelZmieniaTrybOknaTylkoWDol: window.update od modelu może tryb zachować albo obniżyć; podniesienie, także do trybu niższego od bypassPermissions, jest odmową, a okno zostaje bez zmiany.
func TestModelZmieniaTrybOknaTylkoWDol(t *testing.T) {
	a := nowyAdapterOkien(session.NowyNadzorca())
	sesja := a.nadzorca.Rejestr().ZalozSesje("sufit trybu", "", 0)
	wolajace := zalozOknoWTrybie(t, a, sesja.Id, shared.PermissionModeBypassPermissions)
	cel := zalozOknoWTrybie(t, a, sesja.Id, shared.PermissionModeManual)
	ctxModelu := kontekstModeluOkna(wolajace.Id)
	tryb := func(t shared.PermissionMode) *shared.PermissionMode { return &t }

	// Okno wywołujące ma najwyższy tryb, a mimo to model nie podniesie okna ręcznego: sufitem jest tryb okna zmienianego.
	for _, wyzszy := range []shared.PermissionMode{
		shared.PermissionModeAcceptEdits, shared.PermissionModeAuto, shared.PermissionModeBypassPermissions,
	} {
		_, err := a.Zmien(ctxModelu, shared.WindowUpdateRequest{WindowId: cel.Id, PermissionMode: tryb(wyzszy)})
		oczekujOdmowyUprawnien(t, err, "model podnosi okno manual do "+string(wyzszy))
	}
	if okno, _ := a.nadzorca.Rejestr().Okno(cel.Id); okno.TrybUprawnien != shared.PermissionModeManual {
		t.Fatalf("po odmowach okno ma tryb %q, miało zostać manual", okno.TrybUprawnien)
	}

	// Zachowanie trybu i obniżenie przechodzą; zmiana pola innego niż tryb nie dotyka sufitu.
	if _, err := a.Zmien(ctxModelu, shared.WindowUpdateRequest{WindowId: cel.Id, PermissionMode: tryb(shared.PermissionModeManual)}); err != nil {
		t.Fatalf("model zachowuje tryb manual: %v", err)
	}
	if _, err := a.Zmien(ctxModelu, shared.WindowUpdateRequest{WindowId: wolajace.Id, Title: wskaznikTekstu("nowy tytuł")}); err != nil {
		t.Fatalf("model zmienia tytuł okna w trybie bypassPermissions: %v", err)
	}
	odp, err := a.Zmien(ctxModelu, shared.WindowUpdateRequest{WindowId: wolajace.Id, PermissionMode: tryb(shared.PermissionModePlan)})
	if err != nil {
		t.Fatalf("model obniża własne okno do plan: %v", err)
	}
	if odp.Window.PermissionMode != shared.PermissionModePlan {
		t.Errorf("po obniżeniu okno ma tryb %q, miało plan", odp.Window.PermissionMode)
	}

	// Po obniżeniu model nie wróci do wyższego trybu, ale Operator z interfejsu tak.
	_, err = a.Zmien(ctxModelu, shared.WindowUpdateRequest{WindowId: wolajace.Id, PermissionMode: tryb(shared.PermissionModeBypassPermissions)})
	oczekujOdmowyUprawnien(t, err, "model wraca z plan do bypassPermissions")
	odp, err = a.Zmien(context.Background(), shared.WindowUpdateRequest{WindowId: wolajace.Id, PermissionMode: tryb(shared.PermissionModeBypassPermissions)})
	if err != nil {
		t.Fatalf("Operator podnosi tryb okna: %v", err)
	}
	if odp.Window.PermissionMode != shared.PermissionModeBypassPermissions {
		t.Errorf("Operator ustawił bypassPermissions, okno ma %q", odp.Window.PermissionMode)
	}
}
