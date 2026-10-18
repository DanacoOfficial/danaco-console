package transport

import (
	"net"
	"net/netip"
	"sync/atomic"
)

// adresGniazdaRdzenia trzyma adres gniazda, pod którym ten proces rzeczywiście nasłuchuje (po fladze -port, TLS i wskazanym interfejsie), żeby wpis serwera narzędzi nie zgadywał portu ze zmiennej środowiska (C-19).
var adresGniazdaRdzenia atomic.Pointer[string]

// ustawAdresGniazdaRdzenia zapamiętuje adres gniazda widziany z tej samej maszyny: nasłuch na wszystkich interfejsach schodzi na pętlę zwrotną.
func ustawAdresGniazdaRdzenia(nasluch net.Addr, tls bool, sciezka string) {
	host, port, err := net.SplitHostPort(nasluch.String())
	if err != nil {
		return
	}
	if ip, err := netip.ParseAddr(host); err != nil || ip.IsUnspecified() {
		if err == nil && ip.Is6() {
			host = "::1"
		} else {
			host = "127.0.0.1"
		}
	}
	schemat := "ws://"
	if tls {
		schemat = "wss://"
	}
	adres := schemat + net.JoinHostPort(host, port) + sciezka
	adresGniazdaRdzenia.Store(&adres)
}

// AdresGniazdaRdzenia podaje adres gniazda uruchomionego w tym procesie serwera albo pusty napis, gdy nasłuch jeszcze nie ruszył.
func AdresGniazdaRdzenia() string {
	if adres := adresGniazdaRdzenia.Load(); adres != nil {
		return *adres
	}
	return ""
}
