package transport

import (
	"net"
	"net/http"
	"net/netip"
	"path"
	"strings"
)

// hostZadaniaDozwolony chroni gniazdo na pętli zwrotnej przed przepięciem DNS (DNS rebinding): strona obcej domeny, której nazwa wskazuje po zmianie na 127.0.0.1, wysyła Origin równy Host, a biblioteka gniazda taką parę przepuszcza. Sprawdzenie dotyczy wyłącznie żądań przeglądarki (z Origin) bez sekretu nawiązania i bez poświadczenia narzędzi, gdy nasłuch jest na pętli zwrotnej. Przechodzi host będący adresem IP, `localhost`, `*.localhost` oraz host dopasowany do wzorca z wykazu pochodzeń (nastawa pochodzeń dozwolonych — tędy Operator wskazuje domenę za serwerem pośredniczącym).
func (s *Serwer) hostZadaniaDozwolony(r *http.Request, poswiadczone bool) bool {
	if poswiadczone || strings.TrimSpace(s.ustawienia.SekretNawiazania) != "" ||
		strings.TrimSpace(r.Header.Get("Origin")) == "" || !s.nasluchNaPetliZwrotnej() {
		return true
	}
	host := r.Host
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.ToLower(strings.Trim(strings.TrimSuffix(host, "."), "[]"))
	if host == "" {
		return false
	}
	if _, err := netip.ParseAddr(host); err == nil {
		return true
	}
	if host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return true
	}
	for _, wzorzec := range s.pochodzeniaDozwolone() {
		wzorzec = strings.ToLower(strings.TrimSpace(wzorzec))
		if i := strings.Index(wzorzec, "://"); i >= 0 {
			wzorzec = wzorzec[i+3:]
		}
		if dopasowano, err := path.Match(wzorzec, host); err == nil && dopasowano {
			return true
		}
		if dopasowano, err := path.Match(wzorzec, strings.ToLower(r.Host)); err == nil && dopasowano {
			return true
		}
	}
	return false
}

// nasluchNaPetliZwrotnej mówi, że adres nasłuchu wskazuje wyłącznie pętlę zwrotną maszyny.
func (s *Serwer) nasluchNaPetliZwrotnej() bool {
	if s.ustawienia.WszystkieInterfejsy {
		return false
	}
	adres := strings.Trim(strings.TrimSpace(s.ustawienia.Adres), "[]")
	if adres == "localhost" {
		return true
	}
	ip, err := netip.ParseAddr(adres)
	return err == nil && ip.IsLoopback()
}
