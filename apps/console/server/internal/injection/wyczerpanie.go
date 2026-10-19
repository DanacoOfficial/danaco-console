package injection

import (
	"strings"
	"time"
)

// wzorceWyczerpania rozpoznają wyczerpanie limitu w treści komunikatu. Ścieżka
// pierwsza i pewniejsza jest inna — pole rate_limit_info zdarzenia
// rate_limit_event; wzorce łapią przypadki, w których program powiedział
// o limicie samym tekstem.
var wzorceWyczerpania = []string{
	"usage limit reached",
	"rate limit exceeded",
	"rate_limit_error",
	"quota exceeded",
	"429",
}

// Wyczerpanie opisuje rozpoznane wyczerpanie limitu konta wraz z powodem
// rozpoznania oraz chwilą, w której limit konta się odnawia.
type Wyczerpanie struct {
	// Powod jest krótkim opisem źródła rozpoznania dla dziennika i prowenancji.
	Powod string
	// DoChwili jest momentem odnowienia limitu; zero znaczy „nieznany".
	DoChwili time.Time
}

// rozpoznajWyczerpanie ustala, czy tura padła na limicie konta. Bierze pod
// uwagę stan limitu podany przez program, podsumowanie tury oraz wyjście
// diagnostyczne procesu — w tej kolejności wiarygodności.
func rozpoznajWyczerpanie(o obserwacja, bledy string) (Wyczerpanie, bool) {
	if o.Limit != nil && o.Limit.Status == "rejected" {
		return Wyczerpanie{
			Powod:    "limit konta odrzucił wywołanie (" + o.Limit.Rodzaj + ")",
			DoChwili: chwilaOdnowienia(o.Limit.ResetsAt),
		}, true
	}
	if o.Tura != nil && o.Tura.Blad {
		if w, jest := wzorzecWTresci(o.Tura.Tekst, "podsumowanie tury"); jest {
			return w, true
		}
	}
	// Wyjście diagnostyczne wolno czytać tylko przy turze nieudanej: tura udana
	// z "429" w stderr (np. z narzędzia) nie jest wyczerpaniem limitu i nie może
	// blokować konta na godzinę ani wywoływać rotacji i ponownego wykonania.
	if o.Tura == nil || o.Tura.Blad {
		if w, jest := wzorzecWTresci(bledy, "wyjście diagnostyczne procesu"); jest {
			return w, true
		}
	}
	return Wyczerpanie{}, false
}

func wzorzecWTresci(tresc, zrodlo string) (Wyczerpanie, bool) {
	male := strings.ToLower(tresc)
	for _, wzorzec := range wzorceWyczerpania {
		if zawieraWzorzec(male, wzorzec) {
			return Wyczerpanie{Powod: zrodlo + ": " + wzorzec}, true
		}
	}
	return Wyczerpanie{}, false
}

// zawieraWzorzec szuka wzorca w tekście. Wzorzec złożony z samych cyfr (kod
// stanu) liczy się tylko jako osobny człon: „429" w środku numeru portu,
// identyfikatora żądania albo daty bez separatorów nie jest odmową z limitu.
func zawieraWzorzec(tekst, wzorzec string) bool {
	if strings.Trim(wzorzec, "0123456789") != "" {
		return strings.Contains(tekst, wzorzec)
	}
	for od := 0; ; {
		i := strings.Index(tekst[od:], wzorzec)
		if i < 0 {
			return false
		}
		poczatek, koniec := od+i, od+i+len(wzorzec)
		przed := poczatek == 0 || !czyZnakCzlonu(tekst[poczatek-1])
		po := koniec == len(tekst) || !czyZnakCzlonu(tekst[koniec])
		if przed && po {
			return true
		}
		od = poczatek + 1
	}
}

// czyZnakCzlonu odpowiada, czy bajt jest literą ASCII, cyfrą albo
// podkreśleniem, czyli częścią wyrazu lub numeru.
func czyZnakCzlonu(b byte) bool {
	return b == '_' || b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}

func chwilaOdnowienia(sekundy int64) time.Time {
	if sekundy <= 0 {
		return time.Time{}
	}
	return time.Unix(sekundy, 0)
}
