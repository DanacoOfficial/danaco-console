package transport

import "testing"

// Adres IPv6 podany w nawiasach (tak jak w adresie URL) musi dać poprawny adres
// nasłuchu, a nie „[[::1]]:port", którego net.Listen nie przyjmie.
func TestAdresNasluchuAdresIPv6WNawiasach(t *testing.T) {
	przypadki := map[string]string{
		"[::1]":     "[::1]:7777",
		"::1":       "[::1]:7777",
		" [::1] ":   "[::1]:7777",
		"127.0.0.1": "127.0.0.1:7777",
		"localhost": "localhost:7777",
	}
	for adres, oczekiwany := range przypadki {
		u := Ustawienia{Adres: adres, Port: 7777}
		if got := u.adresNasluchu(); got != oczekiwany {
			t.Errorf("adres %q -> %q, oczekiwano %q", adres, got, oczekiwany)
		}
	}
}
