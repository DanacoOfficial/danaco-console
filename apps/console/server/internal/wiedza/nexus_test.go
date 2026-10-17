// Wybór interpretera wskaźnika znaczenia: przy włączonym torze środowisko z katalogu programów, chyba że
// Operator wskazał własny interpreter.
package wiedza

import (
	"testing"

	"danacoconsole/server/internal/zewnetrzne"
)

func TestInterpreterWiedzyIdzieNaSerwerProgramowTylkoBezWlasnegoWskazania(t *testing.T) {
	if nexusInterpretera("") != "" {
		t.Fatal("bez toru interpreter musi zostać lokalny")
	}
	if err := zewnetrzne.WlaczTor(zewnetrzne.UstawieniaToru{SerwerMCP: "/nie/ma/serwera.py"}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(zewnetrzne.WylaczTor)

	for program, oczekiwany := range map[string]string{
		"": "python-wiedza", "python-wiedza": "python-wiedza", "/opt/wlasny/python": "",
	} {
		if wynik := nexusInterpretera(program); wynik != oczekiwany {
			t.Errorf("program %q: środowisko na serwerze programów %q, oczekiwano %q", program, wynik, oczekiwany)
		}
	}
}
