package remote

import "testing"

func TestSprawdzAdresPolaczenia(t *testing.T) {
	zle := []Host{
		{Adres: "-oProxyCommand=touch /tmp/x"},
		{Nazwa: "-F/etc/passwd"},
		{Adres: "host z spacją"},
		{Adres: "host\nnowa-linia"},
		{},
	}
	for _, h := range zle {
		if err := sprawdzAdresPolaczenia(h); err == nil {
			t.Errorf("adres %q powinien zostać odrzucony", h.AdresPolaczenia())
		}
	}
	dobre := []Host{{Adres: "10.0.0.5"}, {Nazwa: "serwer.example.com"}, {Adres: "[::1]"}}
	for _, h := range dobre {
		if err := sprawdzAdresPolaczenia(h); err != nil {
			t.Errorf("adres %q odrzucony: %v", h.AdresPolaczenia(), err)
		}
	}
}

func TestZbudujUruchomienieOdmawiaAdresuOpcji(t *testing.T) {
	_, err := zbudujUruchomienie("/usr/bin/ssh", Host{Id: 1, Adres: "-oProxyCommand=x", KluczHosta: "ssh-ed25519 AAAA"},
		Polecenie{Program: "ls"})
	if err == nil {
		t.Fatal("adres zaczynający się od - dotarł do wiersza poleceń ssh")
	}
}

// Wpis środowiska albo program zaczynający się od „-" byłby dla env opcją
// (-S rozbija napis i go uruchamia), więc komendy z takim wpisem nie składamy.
func TestZbudujUruchomienieOdmawiaOpcjiWSrodowiskuIProgramie(t *testing.T) {
	host := Host{Id: 1, Adres: "10.0.0.5", KluczHosta: "ssh-ed25519 AAAA"}
	zle := []Polecenie{
		{Program: "claude", Srodowisko: []string{"-S/bin/sh -c 'id'=x"}},
		{Program: "claude", Srodowisko: []string{"=pusta"}},
		{Program: "claude", Srodowisko: []string{"1ZLA=x"}},
		{Program: "claude", Srodowisko: []string{"BEZ_ROWNOSCI"}},
		{Program: "-S/bin/sh"},
	}
	for _, p := range zle {
		if _, err := zbudujUruchomienie("/usr/bin/ssh", host, p); err == nil {
			t.Errorf("polecenie %+v dotarło do wiersza poleceń ssh", p)
		}
	}
	for _, p := range []Polecenie{
		{Program: "claude", Srodowisko: []string{"CLAUDE_CONFIG_DIR=/home/a b", "LANG=pl_PL.UTF-8", "_X1=y=z"}},
		{Program: "/usr/bin/claude"},
	} {
		if err := sprawdzPolecenieZdalne(p); err != nil {
			t.Errorf("polecenie %+v odrzucone: %v", p, err)
		}
	}
}
