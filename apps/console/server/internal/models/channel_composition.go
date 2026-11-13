package models

import (
	"reflect"
	"strings"
)

// zbudujKanal zwraca kanał dla wiersza: zachowany, gdy wiersz nie zmienił się
// od poprzedniego odświeżenia, w przeciwnym razie zbudowany fabryką.
func zbudujKanal(d Definicja, fabryki Fabryki, poprzednie map[kluczKanalu]Kanal,
	poprzednieDef map[kluczKanalu]Definicja) (Kanal, bool, string) {
	klucz := kluczKanalu{konto: d.KontoId, klucz: d.Identyfikator()}
	if istniejacy, jest := poprzednie[klucz]; jest && reflect.DeepEqual(poprzednieDef[klucz], d) {
		return istniejacy, true, ""
	}
	fabryka, jest := fabryki[d.KluczAdaptera()]
	if !jest {
		return nil, false, "brak fabryki adaptera " + d.KluczAdaptera()
	}
	kanal, err := fabryka(d)
	if err != nil {
		return nil, false, err.Error()
	}
	if kanal == nil {
		return nil, false, "fabryka adaptera " + d.KluczAdaptera() + " nie zwróciła kanału"
	}
	return kanal, false, ""
}

// kluczeKanalu wskazuje, pod czym kanał jest osiągalny: kontem wiersza wraz
// z identyfikatorem wiersza oraz kodem kanału. Dwie nazwy, bo okno komunikacji
// trzyma identyfikator, a konfiguracja i test posługują się kodem.
func kluczeKanalu(d Definicja) []kluczKanalu {
	nazwy := []string{d.Identyfikator()}
	if kod := strings.TrimSpace(d.Kod); kod != "" {
		nazwy = append(nazwy, kod)
	}
	konta := kontaWiersza(d)
	klucze := make([]kluczKanalu, 0, len(konta)*len(nazwy))
	for _, konto := range konta {
		for _, nazwa := range nazwy {
			klucze = append(klucze, kluczKanalu{konto: konto, klucz: nazwa})
		}
	}
	return klucze
}

// kontaWiersza wylicza konta, którym rejestr wydaje wiersz: konto władające
// wierszem, a przy wierszu konta najstarszego także żądanie bez rozpoznanego
// wskazania, bo tak samo rozstrzyga dane.WarunekKonta w zapytaniach.
func kontaWiersza(d Definicja) []int64 {
	if d.KontoNajstarsze && d.KontoId != 0 {
		return []int64{d.KontoId, 0}
	}
	return []int64{d.KontoId}
}

// nalezyDoKonta rozstrzyga przynależność wiersza tym samym wykazem kont, którym
// rejestr kluczuje zbudowany kanał.
func nalezyDoKonta(d Definicja, konto int64) bool {
	for _, wlasne := range kontaWiersza(d) {
		if wlasne == konto {
			return true
		}
	}
	return false
}

// zamknijNieuzywane zwalnia zasoby kanałów obecnych w poprzedniej mapie, które
// nie zostały zachowane w nowo zbudowanym zestawie kanałów rejestru.
func zamknijNieuzywane(poprzednie map[kluczKanalu]Kanal, zachowane map[Kanal]bool) {
	zamkniete := map[Kanal]bool{}
	for _, kanal := range poprzednie {
		if zachowane[kanal] || zamkniete[kanal] {
			continue
		}
		zamkniete[kanal] = true
		if zamykalny, jest := kanal.(Zamykalny); jest {
			_ = zamykalny.Zamknij()
		}
	}
}
