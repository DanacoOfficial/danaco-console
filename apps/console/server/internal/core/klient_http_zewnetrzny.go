// Odpowiedzialność pliku: wspólny klient HTTP dla pobrań spod adresów, które
// podaje strona trzecia albo model (Studio, przeglądarka, badania, Design,
// webhooki Biblioteki). Klient odmawia połączeń z adresami loopback,
// prywatnymi i link-local, więc treść cudzej strony nie skieruje rdzenia na
// usługi lokalne (127.0.0.1, 169.254.169.254, sieć wewnętrzna).
package core

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"strings"
	"sync"
	"syscall"
	"time"
)

// zmiennaAdresyLokalnePobran pozwala Operatorowi świadomie zezwolić na
// pobrania z adresów lokalnych (np. własny serwer w sieci wewnętrznej).
// Domyślnie adresy lokalne są zablokowane.
const zmiennaAdresyLokalnePobran = "DANACO_POBIERANIE_ADRESY_LOKALNE"

// granicaPrzekierowanPobran to największa liczba skoków przy pobraniu.
const granicaPrzekierowanPobran = 10

// errAdresWewnetrzny mówi, że cel pobrania leży w sieci lokalnej albo
// wewnętrznej, a Operator nie zezwolił na takie pobrania.
var errAdresWewnetrzny = errors.New("adres wskazuje na sieć lokalną albo wewnętrzną, a pobrania stamtąd są wyłączone " +
	"(" + zmiennaAdresyLokalnePobran + "=1 je włącza)")

var siecCGNAT = netip.MustParsePrefix("100.64.0.0/10")

func adresyLokalneDozwolone() bool {
	return strings.TrimSpace(os.Getenv(zmiennaAdresyLokalnePobran)) == "1"
}

// adresWewnetrzny rozstrzyga, czy adres IP jest loopback, prywatny,
// link-local, nieokreślony, multicast albo z puli CGNAT.
func adresWewnetrzny(ip netip.Addr) bool {
	ip = ip.Unmap()
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() || ip.IsInterfaceLocalMulticast() ||
		ip.IsMulticast() || ip.IsUnspecified() || siecCGNAT.Contains(ip)
}

// sprawdzHostPobrania odrzuca hosty, które widać bez rozwiązywania nazwy:
// adresy IP z wykazu wewnętrznych oraz nazwę localhost. Reszta jest
// sprawdzana w chwili łączenia, po rozwiązaniu nazwy.
func sprawdzHostPobrania(host string) error {
	if adresyLokalneDozwolone() {
		return nil
	}
	host = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(host)), ".")
	if host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return errAdresWewnetrzny
	}
	if ip, err := netip.ParseAddr(strings.Trim(host, "[]")); err == nil && adresWewnetrzny(ip) {
		return errAdresWewnetrzny
	}
	return nil
}

// kontrolaPolaczenia sprawdza adres, z którym system zaraz nawiąże
// połączenie, czyli już po rozwiązaniu nazwy — dzięki temu nie da się go
// obejść przestawieniem DNS ani przekierowaniem.
func kontrolaPolaczenia(_, adres string, _ syscall.RawConn) error {
	if adresyLokalneDozwolone() {
		return nil
	}
	host, _, err := net.SplitHostPort(adres)
	if err != nil {
		return err
	}
	ip, err := netip.ParseAddr(host)
	if err != nil {
		return fmt.Errorf("adres docelowy %q nie jest adresem IP", host)
	}
	if adresWewnetrzny(ip) {
		return errAdresWewnetrzny
	}
	return nil
}

// transportZewnetrzny oddaje transport HTTP z kontrolą adresu docelowego.
// Transport jest jeden na proces: klient składany na każde pobranie z własnym
// transportem gubiłby pulę połączeń i zostawiał bezczynne połączenia bez właściciela.
var transportZewnetrzny = sync.OnceValue(func() *http.Transport {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	zKontrola := &net.Dialer{
		Timeout:   30 * time.Second,
		KeepAlive: 30 * time.Second,
		Control:   kontrolaPolaczenia,
	}
	bezKontroli := &net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second}
	// Połączenie z pośrednikiem z zmiennych środowiskowych wskazał Operator
	// (często adres wewnętrzny firmy), więc jego adres nie podlega blokadzie;
	// cel pobrania rozwiązuje i tak pośrednik.
	transport.DialContext = func(ctx context.Context, siec, adres string) (net.Conn, error) {
		if adresPosrednika(adres) {
			return bezKontroli.DialContext(ctx, siec, adres)
		}
		return zKontrola.DialContext(ctx, siec, adres)
	}
	return transport
})

// adresPosrednika mówi, czy host:port jest adresem pośrednika HTTP(S) z
// zmiennych środowiskowych procesu.
func adresPosrednika(adres string) bool {
	for _, nazwa := range []string{"HTTPS_PROXY", "https_proxy", "HTTP_PROXY", "http_proxy", "ALL_PROXY", "all_proxy"} {
		wartosc := strings.TrimSpace(os.Getenv(nazwa))
		if wartosc == "" {
			continue
		}
		if !strings.Contains(wartosc, "://") {
			wartosc = "http://" + wartosc
		}
		adresURL, err := url.Parse(wartosc)
		if err != nil || adresURL.Hostname() == "" {
			continue
		}
		port := adresURL.Port()
		if port == "" {
			switch adresURL.Scheme {
			case "https":
				port = "443"
			case "socks5", "socks5h":
				port = "1080"
			default:
				port = "80"
			}
		}
		if strings.EqualFold(net.JoinHostPort(adresURL.Hostname(), port), adres) {
			return true
		}
	}
	return false
}

// przekierowaniaZewnetrzne ogranicza liczbę skoków i sprawdza host każdego
// z nich.
func przekierowaniaZewnetrzne(zadanie *http.Request, przebyte []*http.Request) error {
	if len(przebyte) >= granicaPrzekierowanPobran {
		return fmt.Errorf("zbyt wiele przekierowań (granica %d)", granicaPrzekierowanPobran)
	}
	return sprawdzHostPobrania(zadanie.URL.Hostname())
}

// klientZewnetrzny oddaje klienta HTTP do pobrań spod cudzych adresów, z
// limitem czasu i blokadą adresów wewnętrznych. Przed żądaniem wołający
// powinien przejść przez zadanieZewnetrzne albo sprawdzić host sam.
func klientZewnetrzny(limitCzasu time.Duration) *http.Client {
	return &http.Client{
		Timeout:       limitCzasu,
		Transport:     transportZewnetrzny(),
		CheckRedirect: przekierowaniaZewnetrzne,
	}
}

// zadanieZewnetrzne składa żądanie GET/POST i od razu odrzuca host, który
// widać jako wewnętrzny (adres IP, localhost).
func zadanieZewnetrzne(ctx context.Context, metoda, adres string, tresc io.Reader) (*http.Request, error) {
	zadanie, err := http.NewRequestWithContext(ctx, metoda, adres, tresc)
	if err != nil {
		return nil, err
	}
	if err := sprawdzHostPobrania(zadanie.URL.Hostname()); err != nil {
		return nil, err
	}
	return zadanie, nil
}
