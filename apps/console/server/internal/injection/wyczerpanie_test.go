package injection

import "testing"

func TestRozpoznajWyczerpanieTuraUdanaZeStderr429(t *testing.T) {
	udana := obserwacja{Tura: &ZakonczenieTury{Blad: false, Tekst: "gotowe"}}
	if _, jest := rozpoznajWyczerpanie(udana, "narzędzie: HTTP 429 Too Many Requests"); jest {
		t.Fatal("tura udana z 429 w stderr uznana za wyczerpanie limitu")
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
