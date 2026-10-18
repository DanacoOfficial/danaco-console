package konfig

import "testing"

// Katalog nie niesie wartości domyślnej dla mailer.startTLS: domyślne „true”
// przesłaniałoby DANACO_NADAWCA_STARTTLS=false ze startu serwera, bo odczyt
// nastawy nie odróżnia wartości domyślnej od zapisu Operatora.
func TestKatalogNadawcaStartTLSBezWartosciDomyslnej(t *testing.T) {
	for _, d := range definicjeAplikacji() {
		if d.Klucz == KluczNadawcaStartTLS {
			if d.Domyslna != "" {
				t.Errorf("%s ma wartość domyślną %q — przesłoni wybór ze startu", d.Klucz, d.Domyslna)
			}
			return
		}
	}
	t.Fatalf("katalog nie zawiera %s", KluczNadawcaStartTLS)
}
