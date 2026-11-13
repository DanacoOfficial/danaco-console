package envvars

import "testing"

func TestNazwaObowiazujacaMaPierwszenstwo(t *testing.T) {
	t.Setenv("DANACO_ROLE", "interfejs")
	t.Setenv("DANACO_ROLA", "wykonawca")
	if got := Getenv("DANACO_ROLE"); got != "interfejs" {
		t.Fatalf("Getenv = %q, oczekiwano wartości nazwy obowiązującej", got)
	}
}

func TestNazwaDawnaGdyBrakObowiazujacej(t *testing.T) {
	t.Setenv("DANACO_ROLA", "wykonawca")
	if got, jest := LookupEnv("DANACO_ROLE"); !jest || got != "wykonawca" {
		t.Fatalf("LookupEnv = %q, %v, oczekiwano wartości nazwy dawnej", got, jest)
	}
}

func TestZmiennaSpozaTabeliCzytanaWprost(t *testing.T) {
	t.Setenv("DANACO_PORT", "17870")
	if got := Getenv("DANACO_PORT"); got != "17870" {
		t.Fatalf("Getenv = %q", got)
	}
	if _, jest := LookupEnv("DANACO_NIEISTNIEJACA_ZMIENNA"); jest {
		t.Fatal("zmienna nieustawiona zgłoszona jako ustawiona")
	}
}
