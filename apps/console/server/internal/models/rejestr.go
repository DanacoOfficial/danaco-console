package models

import (
	"context"
	"strings"
	"sync"

	"danacoconsole/server/internal/dane"
	"danacoconsole/shared"
)

// kluczKanalu wskazuje kanał w rejestrze: konto Operatora i nazwę wiersza.
// Konto stoi w kluczu, bo rejestr jest jeden na proces (decyzja 34) i odczyt
// samą nazwą sięgnąłby kanału cudzego konta wraz z jego poświadczeniem.
type kluczKanalu struct {
	konto int64
	klucz string
}

// Pominiety opisuje wiersz rejestru, dla którego adapter nie powstał. Rejestr
// takiego wiersza nie przemilcza i nie przerywa przez niego budowy — kanał
// nieudany jest jawny, pozostałe pracują.
type Pominiety struct {
	Kod     string `json:"code"`
	Adapter string `json:"adapter"`
	Powod   string `json:"reason"`
}

// Rejestr trzyma kanały modelu zbudowane w czasie działania z wierszy tabeli
// kanal_modelu. Żaden kanał nie jest wpisany w kod na sztywno: dopisanie kanału
// to dopisanie wiersza i odświeżenie rejestru.
type Rejestr struct {
	// odswiezanie serializuje Odswiez: dwa równoległe biegi startowałyby z tego samego
	// stanu poprzedniego i zamykały instancje zachowane przez drugi bieg (C-12).
	odswiezanie sync.Mutex
	mu          sync.RWMutex
	zrodlo      ZrodloDefinicji
	fabryki     Fabryki
	kanaly      map[kluczKanalu]Kanal
	definicje   map[kluczKanalu]Definicja
	wykaz       []Definicja
	pominiete   []Pominiety
}

// NowyRejestr składa pusty rejestr nad źródłem wierszy i zestawem fabryk.
// Kanały powstają dopiero przy Odswiez — konstruktor niczego nie odpytuje.
func NowyRejestr(zrodlo ZrodloDefinicji, fabryki Fabryki) *Rejestr {
	pelne := Fabryki{}
	for klucz, fabryka := range fabryki {
		pelne[klucz] = fabryka
	}
	return &Rejestr{
		zrodlo:    zrodlo,
		fabryki:   pelne,
		kanaly:    map[kluczKanalu]Kanal{},
		definicje: map[kluczKanalu]Definicja{},
	}
}

// UstawFabryke dokłada fabrykę adaptera pod kluczem danych. Tą drogą pakiet
// internal/injection wnosi kanał główny CLI, nie zmieniając ani rejestru,
// ani wierszy w bazie.
func (r *Rejestr) UstawFabryke(klucz string, fabryka Fabryka) {
	if r == nil || strings.TrimSpace(klucz) == "" || fabryka == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.fabryki[klucz] = fabryka
}

// Odswiez czyta wiersze na nowo i przebudowuje kanały. Wywoływany przy starcie
// oraz po zmianie rejestru kanałów. Kanał, którego wiersz się nie zmienił,
// zachowuje swoją instancję.
func (r *Rejestr) Odswiez(ctx context.Context) error {
	r.odswiezanie.Lock()
	defer r.odswiezanie.Unlock()
	definicje, err := r.zrodlo.Definicje(ctx)
	if err != nil {
		return err
	}

	r.mu.Lock()
	poprzednie := r.kanaly
	poprzednieDef := r.definicje
	// Kopia fabryk: budowa kanałów biegnie bez zamka, UstawFabryke może
	// równolegle dopisać wpis do mapy.
	fabryki := make(Fabryki, len(r.fabryki))
	for klucz, fabryka := range r.fabryki {
		fabryki[klucz] = fabryka
	}
	r.mu.Unlock()

	kanaly := map[kluczKanalu]Kanal{}
	nowe := map[kluczKanalu]Definicja{}
	wykaz := make([]Definicja, 0, len(definicje))
	pominiete := make([]Pominiety, 0)
	zachowane := map[Kanal]bool{}

	for _, d := range definicje {
		wykaz = append(wykaz, d)
		if !d.Aktywny {
			continue
		}
		kanal, zachowany, powod := zbudujKanal(d, fabryki, poprzednie, poprzednieDef)
		if kanal == nil {
			pominiete = append(pominiete, Pominiety{Kod: d.Kod, Adapter: d.KluczAdaptera(), Powod: powod})
			continue
		}
		if zachowany {
			zachowane[kanal] = true
		}
		for _, klucz := range kluczeKanalu(d) {
			kanaly[klucz] = kanal
			nowe[klucz] = d
		}
	}

	r.mu.Lock()
	r.kanaly, r.definicje, r.wykaz, r.pominiete = kanaly, nowe, wykaz, pominiete
	r.mu.Unlock()

	zamknijNieuzywane(poprzednie, zachowane)
	return nil
}

// Kanal zwraca zbudowany kanał modelu konta z kontekstu żądania, odnaleziony po
// identyfikatorze wiersza rejestru albo po kodzie kanału. Kanał cudzego konta
// jest dla żądania nieobecny, choć rejestr trzyma go dla właściciela.
func (r *Rejestr) Kanal(ctx context.Context, klucz string) (Kanal, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	kanal, jest := r.kanaly[kluczZadania(ctx, klucz)]
	return kanal, jest
}

// Definicja zwraca wiersz źródłowy kanału konta z kontekstu żądania, zbudowanego
// i czynnego w danej chwili działania.
func (r *Rejestr) Definicja(ctx context.Context, klucz string) (Definicja, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	d, jest := r.definicje[kluczZadania(ctx, klucz)]
	return d, jest
}

// Wykaz zwraca wiersze rejestru należące do konta z kontekstu żądania,
// w kolejności ich odczytu z tabeli i łącznie z wierszami kanałów nieczynnych.
func (r *Rejestr) Wykaz(ctx context.Context) []Definicja {
	konto := dane.KontoOperatora(ctx)
	r.mu.RLock()
	defer r.mu.RUnlock()
	wykaz := make([]Definicja, 0, len(r.wykaz))
	for _, d := range r.wykaz {
		if nalezyDoKonta(d, konto) {
			wykaz = append(wykaz, d)
		}
	}
	return wykaz
}

// Kontrakt zwraca wykaz kanałów konta z kontekstu żądania w kształcie kontraktu,
// gotowy dla odpowiedzi channel.list. Ograniczenie do kanałów czynnych
// rozstrzyga wywołujący, na podstawie zbudowanego adaptera.
func (r *Rejestr) Kontrakt(ctx context.Context, tylkoCzynne bool) []shared.Channel {
	konto := dane.KontoOperatora(ctx)
	r.mu.RLock()
	defer r.mu.RUnlock()
	kanaly := make([]shared.Channel, 0, len(r.wykaz))
	for _, d := range r.wykaz {
		if !nalezyDoKonta(d, konto) {
			continue
		}
		if tylkoCzynne {
			if !d.Aktywny {
				continue
			}
			if _, gotowy := r.kanaly[kluczKanalu{konto: konto, klucz: d.Identyfikator()}]; !gotowy {
				continue
			}
		}
		kanaly = append(kanaly, d.Kontrakt())
	}
	return kanaly
}

// kluczZadania składa klucz odczytu z konta żądania i nazwy wskazanej przez
// wołającego — jedno miejsce, w którym granica konta wchodzi do odczytu.
func kluczZadania(ctx context.Context, klucz string) kluczKanalu {
	return kluczKanalu{konto: dane.KontoOperatora(ctx), klucz: strings.TrimSpace(klucz)}
}

// Pominiete zwraca wiersze rejestru, dla których żadna fabryka nie zbudowała
// odpowiadającego im adaptera kanału.
func (r *Rejestr) Pominiete() []Pominiety {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return append([]Pominiety(nil), r.pominiete...)
}

// Zamknij zwalnia zasoby wszystkich kanałów zbudowanych w rejestrze i kończy
// ich działanie w uporządkowany sposób.
func (r *Rejestr) Zamknij() error {
	r.mu.Lock()
	kanaly := r.kanaly
	r.kanaly, r.definicje = map[kluczKanalu]Kanal{}, map[kluczKanalu]Definicja{}
	r.mu.Unlock()
	zamknijNieuzywane(kanaly, map[Kanal]bool{})
	return nil
}
