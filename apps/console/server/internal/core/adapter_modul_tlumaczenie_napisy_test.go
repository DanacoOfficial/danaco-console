package core

import "testing"

// TestCzasNapisowMsZnacznikPustyNieJestCzasem mierzy rozbiór znacznika czasu napisów: pusty
// albo złożony z samych spacji znacznik daje -1, a nie panikę rozbioru.
func TestCzasNapisowMsZnacznikPustyNieJestCzasem(t *testing.T) {
	for _, zapis := range []string{"", "   ", "\t"} {
		if wynik := czasNapisowMs(zapis); wynik != -1 {
			t.Errorf("czasNapisowMs(%q) = %d, miało być -1", zapis, wynik)
		}
	}
	if wynik := czasNapisowMs(" 00:00:01,500 "); wynik != 1500 {
		t.Errorf("czasNapisowMs(\"00:00:01,500\") = %d, miało być 1500", wynik)
	}
}

// TestKwestieZTekstuPomijajaLinieBezKonca mierzy skutek: linia przedziału bez końca (częsta
// usterka ręcznie edytowanych napisów) odrzuca tylko własną kwestię, a plik się wczytuje.
func TestKwestieZTekstuPomijajaLinieBezKonca(t *testing.T) {
	tresc := "1\n00:00:01,000 -->\nZepsuta kwestia\n\n2\n00:00:03,000 --> 00:00:04,500\nDruga kwestia\n"
	kwestie := kwestieZTekstu(tresc)
	if len(kwestie) != 1 {
		t.Fatalf("wczytano %d kwestii, miała zostać jedna: %+v", len(kwestie), kwestie)
	}
	if kwestie[0].PoczatekMs != 3000 || kwestie[0].KoniecMs != 4500 {
		t.Errorf("kwestia niesie czas %d–%d, miała 3000–4500", kwestie[0].PoczatekMs, kwestie[0].KoniecMs)
	}
}
