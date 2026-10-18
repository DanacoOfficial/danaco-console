package zdalne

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
