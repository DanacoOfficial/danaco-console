package transport

import (
	"net"
	"testing"
)

func TestAdresGniazdaRdzeniaZRzeczywistegoNasluchu(t *testing.T) {
	przypadki := []struct {
		nasluch    string
		tls        bool
		oczekiwany string
	}{
		{"127.0.0.1:4711", false, "ws://127.0.0.1:4711/ws"},
		{"0.0.0.0:4712", false, "ws://127.0.0.1:4712/ws"},
		{"[::]:4713", true, "wss://[::1]:4713/ws"},
	}
	for _, p := range przypadki {
		addr, err := net.ResolveTCPAddr("tcp", p.nasluch)
		if err != nil {
			t.Fatal(err)
		}
		ustawAdresGniazdaRdzenia(addr, p.tls, "/ws")
		if got := AdresGniazdaRdzenia(); got != p.oczekiwany {
			t.Errorf("nasłuch %s: adres %q, oczekiwano %q", p.nasluch, got, p.oczekiwany)
		}
	}
}
