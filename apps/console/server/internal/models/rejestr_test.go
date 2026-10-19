package models

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
)

type zrodloStale struct{ wiersze []Definicja }

func (z zrodloStale) Definicje(context.Context) ([]Definicja, error) { return z.wiersze, nil }

// kanalZasobny liczy zamknięcia, żeby wykryć zamknięcie kanału wciąż używanego.
type kanalZasobny struct {
	def       Definicja
	zamkniety atomic.Int32
}

func (k *kanalZasobny) Kod() string                                     { return k.def.Kod }
func (k *kanalZasobny) Definicja() Definicja                            { return k.def }
func (k *kanalZasobny) Wyslij(context.Context, Zapytanie, Ujscie) error { return nil }
func (k *kanalZasobny) Zamknij() error                                  { k.zamkniety.Add(1); return nil }

// Równoległe Odswiez nie zamyka kanału, który rejestr trzyma po obu biegach (C-12).
func TestOdswiezRownolegleNieZamykaZachowanegoKanalu(t *testing.T) {
	wiersz := Definicja{Id: 1, Kod: "k1", Rodzaj: "zasobny", Aktywny: true}
	var zbudowane []*kanalZasobny
	var mu sync.Mutex
	fabryki := Fabryki{"zasobny": func(d Definicja) (Kanal, error) {
		k := &kanalZasobny{def: d}
		mu.Lock()
		zbudowane = append(zbudowane, k)
		mu.Unlock()
		return k, nil
	}}
	r := NowyRejestr(zrodloStale{wiersze: []Definicja{wiersz}}, fabryki)
	if err := r.Odswiez(context.Background()); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); _ = r.Odswiez(context.Background()) }()
	}
	wg.Wait()

	aktualny, jest := r.Kanal(context.Background(), "k1")
	if !jest {
		t.Fatal("kanał zniknął z rejestru")
	}
	if n := aktualny.(*kanalZasobny).zamkniety.Load(); n != 0 {
		t.Errorf("kanał trzymany przez rejestr został zamknięty %d razy", n)
	}
}
