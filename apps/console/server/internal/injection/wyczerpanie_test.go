package injection

import "testing"

func TestRozpoznajWyczerpanieTuraUdanaZeStderr429(t *testing.T) {
	udana := obserwacja{Tura: &ZakonczenieTury{Blad: false, Tekst: "gotowe"}}
	if _, jest := rozpoznajWyczerpanie(udana, "narzędzie: HTTP 429 Too Many Requests"); jest {
		t.Fatal("tura udana z 429 w stderr uznana za wyczerpanie limitu")
	}
}

// Kod 429 liczy się tylko jako osobny człon: port, identyfikator żądania albo
// data bez separatorów nie mogą zablokować konta na godzinę.
func TestRozpoznajWyczerpanieIgnorujeCyfry429WSrodkuLiczby(t *testing.T) {
	nieudana := obserwacja{Tura: &ZakonczenieTury{Blad: true, Tekst: "połączenie z 127.0.0.1:14290 zerwane"}}
	for _, tresc := range []string{
		"połączenie z 127.0.0.1:14290 zerwane",
		"request_id req_01429abc nie powiódł się",
		"zapis z 20260429 odrzucony",
	} {
		if w, jest := rozpoznajWyczerpanie(nieudana, tresc); jest {
			t.Errorf("%q uznano za wyczerpanie limitu: %+v", tresc, w)
		}
	}
	for _, tresc := range []string{
		"HTTP 429 Too Many Requests",
		"status=429",
		"error: 429.",
		"429",
	} {
		if _, jest := rozpoznajWyczerpanie(nieudana, tresc); !jest {
			t.Errorf("%q nie rozpoznano jako wyczerpanie limitu", tresc)
		}
	}
}

func TestRozpoznajWyczerpanieTuraNieudana(t *testing.T) {
	nieudana := obserwacja{Tura: &ZakonczenieTury{Blad: true, Tekst: "coś poszło źle"}}
	if _, jest := rozpoznajWyczerpanie(nieudana, "Usage limit reached"); !jest {
		t.Error("tura nieudana z komunikatem o limicie w stderr nie została rozpoznana")
	}
	if _, jest := rozpoznajWyczerpanie(obserwacja{}, "rate_limit_error"); !jest {
		t.Error("brak podsumowania tury z komunikatem o limicie w stderr nie został rozpoznany")
	}
	odrzucony := obserwacja{Tura: &ZakonczenieTury{Blad: false}, Limit: &limitTempaCLI{Status: "rejected"}}
	if _, jest := rozpoznajWyczerpanie(odrzucony, ""); !jest {
		t.Error("jawne odrzucenie przez limit konta powinno być rozpoznane także przy turze bez błędu")
	}
}
