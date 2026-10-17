// Plik egzekwuje zakres dostep_sieciowy: połączenia wychodzące zestawiane i konfigurowane przez
// rdzeń w imieniu okna, dopuszczając wyłącznie maszyny, którym Operator dał jawne nadanie.
package core

import (
	"strings"

	"danacoconsole/server/internal/konfig"
	"danacoconsole/server/internal/session"
	"danacoconsole/shared"
)

// guardSieci rozstrzyga, czy adres mieści się w obszarze sieciowym okna komunikacji tego rdzenia platformy.
type guardSieci struct {
	zasady session.Zasady
	hosty  map[string]struct{}
}

// nowyGuardSieci składa mechanizm guard z zasad izolacji i kompletu nadań okna. Zakres
// wyłączony daje mechanizm guard przepuszczający wszystko — wspólny dostęp sieciowy
// serwera jest stanem wyjściowym platformy.
func nowyGuardSieci(zasady session.Zasady, nadania []NadanieSerweraMcp) *guardSieci {
	return &guardSieci{zasady: zasady, hosty: hostyNadan(nadania)}
}

// hostyNadan wylicza maszyny jawnie nadane oknu. Odsiew nadań nieczynnych
// i punktów niebędących maszyną robi uporzadkowaneNadania, a nazwę maszyny
// wyprowadza AdresSerweraMcp — ten sam kod, który składa wpis serwera MCP w konfiguracji
// MCP.
func hostyNadan(nadania []NadanieSerweraMcp) map[string]struct{} {
	hosty := make(map[string]struct{}, len(nadania))
	for _, nadanie := range uporzadkowaneNadania(nadania) {
		if host := strings.ToLower(strings.TrimSpace(AdresSerweraMcp(nadanie.Punkt).Host)); host != "" {
			hosty[host] = struct{}{}
		}
	}
	return hosty
}

// sprawdzAdres odrzuca połączenie wychodzące do maszyny, której Operator nie
// nadał oknu. Adres bez nazwy maszyny również odpada: przy izolacji włączonej
// nie ma czego porównać z wykazem nadań.
func (s *guardSieci) sprawdzAdres(adres string) error {
	if s == nil || !s.zasady.DostepSieciowy {
		return nil
	}
	host := hostAdresu(adres)
	if host == "" {
		return session.NoweNaruszenie(konfig.KluczIzolacjaDostepSieciowy,
			"adres "+strings.TrimSpace(adres)+" nie wskazuje maszyny, więc nie mieści się w nadaniach okna")
	}
	if _, jest := s.hosty[host]; !jest {
		return session.NoweNaruszenie(konfig.KluczIzolacjaDostepSieciowy,
			"maszyna "+host+" nie jest nadana temu oknu")
	}
	return nil
}

// serweryMcp przepuszcza wykaz serwerów MCP podawany procesowi modelu. Serwer MCP
// spoza nadań okna zatrzymuje złożenie konfiguracji — wykaz obcięty po cichu
// dawałby Operatorowi obraz niezgodny z tym, co dostał proces.
func (s *guardSieci) serweryMcp(punkty []shared.AccessPoint) ([]shared.AccessPoint, error) {
	if s == nil || !s.zasady.DostepSieciowy {
		return punkty, nil
	}
	for _, punkt := range punkty {
		if punkt.Kind != shared.AccessPointKindMcpBridge {
			continue
		}
		if err := s.sprawdzAdres(AdresSerweraMcp(punkt).Host); err != nil {
			return nil, err
		}
	}
	return punkty, nil
}

// hostAdresu wyłuskuje nazwę maszyny z adresu połączenia wychodzącego: adresu
// URL, zapisu host:port albo samej nazwy. Zapis IPv6 w nawiasach kwadratowych
// wraca bez nawiasów, żeby porównanie z wykazem nadań szło po tej samej postaci.
func hostAdresu(adres string) string {
	tekst := strings.TrimSpace(adres)
	if podzial := strings.Index(tekst, "://"); podzial >= 0 {
		tekst = tekst[podzial+3:]
	}
	if podzial := strings.IndexAny(tekst, "/?#"); podzial >= 0 {
		tekst = tekst[:podzial]
	}
	if podzial := strings.LastIndex(tekst, "@"); podzial >= 0 {
		tekst = tekst[podzial+1:]
	}
	if strings.HasPrefix(tekst, "[") {
		if koniec := strings.Index(tekst, "]"); koniec > 0 {
			return strings.ToLower(tekst[1:koniec])
		}
	}
	if podzial := strings.LastIndex(tekst, ":"); podzial >= 0 && portPoprawny(tekst[podzial+1:]) {
		tekst = tekst[:podzial]
	}
	return strings.ToLower(strings.TrimSpace(tekst))
}
