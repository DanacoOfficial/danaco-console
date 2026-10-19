// Plik wyznacza granicę zapisu kanałów dla modelu: czynności channel.add i channel.update wołane z gniazda serwera narzędzi (model albo klawiatura asystenta) przechodzą ścisłą kontrolę parametrów, a Operator z okna interfejsu zachowuje pełną swobodę (np. lokalny punkt końcowy modelu).
package core

import (
	"context"
	"encoding/json"
	"net"
	"net/netip"
	"net/url"
	"strings"
	"time"
)

// Parametry wiersza rejestru kanałów, które wskazują na wykonanie programu albo na ocenę mocy modeli. Model ich nie ustawia: pierwszy uruchamia dowolny plik, kolejne dwa są wskazaniem Operatora, na którym stoi sufit siły doradcy.
var parametryKanaluTylkoOperatora = []string{"program", "sila", "doradca"}

// Adresy punktu końcowego, które model może wskazać wyłącznie publicznym hostem po https.
var parametryAdresowKanalu = []string{"base_url", "adres_edycji"}

// kluczProgramuTylkoOperatora wskazuje ustawienia rodzaju ścieżka, które nazywają program uruchamiany przez rdzeń (interpreter wiedzy i mowy, program kanału głównego). Model, ustawiając je przez config.set, ominąłby bramkę procesów terminala (C-N02).
func kluczProgramuTylkoOperatora(klucz string) bool {
	switch strings.TrimSpace(klucz) {
	case "wiedza_program", "mowa_program", "harness.program_claude":
		return true
	}
	return false
}

// przedrostekOdwolaniaModelu jest jedyną postacią odwołania do poświadczenia, jaką ustawia model: wpis magazynu poświadczeń w przestrzeni kanałów. Nazwa zmiennej środowiskowej i wpisy magazynu poświadczeń innych modułów (konta, poczta) są dla modelu poza zasięgiem.
const przedrostekOdwolaniaModelu = "sejf:kanal-"

const granicaRozwiazaniaHostaKanalu = 5 * time.Second

// rozwiazywaczHostaKanalu podaje adresy hosta; zmienna pozwala sprawdzianom obejść sieć.
var rozwiazywaczHostaKanalu = func(ctx context.Context, host string) ([]netip.Addr, error) {
	ctx, odwolaj := context.WithTimeout(ctx, granicaRozwiazaniaHostaKanalu)
	defer odwolaj()
	return net.DefaultResolver.LookupNetIP(ctx, "ip", host)
}

// zNarzedzi mówi, że zapis kanału idzie z gniazda serwera narzędzi, nie z okna Operatora.
func zNarzedzi(ctx context.Context) bool {
	return tozsamoscZKontekstu(ctx).Narzedzia()
}

// sprawdzParametryKanaluModelu odrzuca konfigurację, której model nie może zapisać. poprzednieOdwolanie to odwołanie już zapisane w wierszu (puste przy dodawaniu): jego niezmienione powtórzenie nie jest zmianą.
func sprawdzParametryKanaluModelu(ctx context.Context, config json.RawMessage, poprzednieOdwolanie string) error {
	if len(config) == 0 {
		return nil
	}
	var parametry map[string]any
	if err := json.Unmarshal(config, &parametry); err != nil {
		return bladWskazaniaKanalu("config kanału musi być obiektem JSON")
	}
	for _, klucz := range parametryKanaluTylkoOperatora {
		if _, jest := parametry[klucz]; jest {
			return bladWskazaniaKanalu("parametr `" + klucz + "` kanału ustawia Operator w oknie interfejsu, nie model")
		}
	}
	for _, klucz := range parametryAdresowKanalu {
		wartosc, jest := parametry[klucz]
		if !jest {
			continue
		}
		adres, tekst := wartosc.(string)
		if !tekst {
			return bladWskazaniaKanalu("parametr `" + klucz + "` kanału musi być tekstem")
		}
		if err := sprawdzAdresKanaluModelu(ctx, klucz, adres); err != nil {
			return err
		}
	}
	if wartosc, jest := parametry[kluczOdwolaniaKanalu]; jest && wartosc != nil {
		odwolanie, tekst := wartosc.(string)
		if !tekst {
			return bladWskazaniaKanalu("`credentialRef` musi być tekstem")
		}
		odwolanie = strings.TrimSpace(odwolanie)
		if odwolanie != "" && odwolanie != strings.TrimSpace(poprzednieOdwolanie) &&
			!strings.HasPrefix(odwolanie, przedrostekOdwolaniaModelu) {
			return bladWskazaniaKanalu("model wskazuje poświadczenie kanału wyłącznie wpisem sejfu `" +
				przedrostekOdwolaniaModelu + "...`; nazwę zmiennej środowiskowej i cudze wpisy sejfu ustawia Operator")
		}
	}
	return nil
}

// sprawdzZmianeAdresuKanaluZPoswiadczeniem odmawia modelowi przeniesienia kanału z poświadczeniem pod inny adres. sprawdzParametryKanaluModelu uznaje powtórzone, niezmienione odwołanie za nie-zmianę, więc bez tej reguły model zostawiłby odwołanie Operatora (zmienną środowiskową albo wpis magazynu poświadczeń) i podmienił base_url na własny publiczny host: następne wywołanie kanału wysłałoby tam klucz. Zmiana adresu kanału z kluczem należy do Operatora; model zakłada wtedy kanał nowy.
func sprawdzZmianeAdresuKanaluZPoswiadczeniem(nowe json.RawMessage, stare, poprzednieOdwolanie string) error {
	if strings.TrimSpace(poprzednieOdwolanie) == "" {
		return nil
	}
	var nowy, dawny map[string]any
	if json.Unmarshal(nowe, &nowy) != nil {
		return nil // nieczytelną konfigurację odrzuci sprawdzParametryKanaluModelu
	}
	_ = json.Unmarshal([]byte(stare), &dawny)
	for _, klucz := range parametryAdresowKanalu {
		adres, _ := nowy[klucz].(string)
		adres = strings.TrimSpace(adres)
		if adres == "" {
			continue
		}
		dotychczasowy, _ := dawny[klucz].(string)
		if tenSamHostKanalu(adres, dotychczasowy) {
			continue
		}
		return bladWskazaniaKanalu("`" + klucz + "` kanału z poświadczeniem zmienia Operator w oknie interfejsu, nie model — " +
			"klucz pojechałby pod nowy adres; model zakłada wtedy kanał nowy")
	}
	return nil
}

// tenSamHostKanalu odpowiada, czy dwa adresy mają ten sam schemat i host (z portem); ścieżka może się różnić.
func tenSamHostKanalu(a, b string) bool {
	pierwszy, err := url.Parse(strings.TrimSpace(a))
	if err != nil || pierwszy.Host == "" {
		return false
	}
	drugi, err := url.Parse(strings.TrimSpace(b))
	if err != nil || drugi.Host == "" {
		return false
	}
	return strings.EqualFold(pierwszy.Scheme, drugi.Scheme) && strings.EqualFold(pierwszy.Host, drugi.Host)
}

// sprawdzAdresKanaluModelu wymaga adresu https z publicznym hostem: bez pętli zwrotnej, sieci prywatnych, link-local i metadanych chmury.
func sprawdzAdresKanaluModelu(ctx context.Context, klucz, adres string) error {
	odmowa := func(powod string) error {
		return bladWskazaniaKanalu("`" + klucz + "` kanału wskazanego przez model: " + powod)
	}
	adres = strings.TrimSpace(adres)
	if adres == "" {
		return nil
	}
	parsowany, err := url.Parse(adres)
	if err != nil || parsowany.Host == "" {
		return odmowa("nieprawidłowy adres URL")
	}
	if !strings.EqualFold(parsowany.Scheme, "https") {
		return odmowa("dozwolony jest wyłącznie schemat https")
	}
	if parsowany.User != nil {
		return odmowa("adres nie może zawierać danych logowania")
	}
	host := strings.ToLower(strings.TrimSuffix(parsowany.Hostname(), "."))
	if host == "" || host == "localhost" || strings.HasSuffix(host, ".localhost") ||
		strings.HasSuffix(host, ".local") || strings.HasSuffix(host, ".internal") ||
		strings.HasSuffix(host, ".lan") || strings.HasSuffix(host, ".home.arpa") {
		return odmowa("host lokalny lub wewnętrzny jest niedozwolony")
	}
	if ip, err := netip.ParseAddr(host); err == nil {
		if !adresPubliczny(ip) {
			return odmowa("adres IP spoza sieci publicznej jest niedozwolony")
		}
		return nil
	}
	adresy, err := rozwiazywaczHostaKanalu(ctx, host)
	if err != nil || len(adresy) == 0 {
		return odmowa("nie udało się rozwiązać hosta " + host)
	}
	for _, ip := range adresy {
		if !adresPubliczny(ip) {
			return odmowa("host " + host + " wskazuje adres spoza sieci publicznej")
		}
	}
	return nil
}

// adresPubliczny odpowiada, czy adres leży w globalnie routowalnej sieci; wykaz adresów wewnętrznych jest wspólny z klientem pobrań (adresWewnetrzny w klient_http_zewnetrzny.go).
func adresPubliczny(ip netip.Addr) bool {
	return ip.IsValid() && !adresWewnetrzny(ip)
}

// zachowajParametryOperatora przenosi do nowej konfiguracji parametry zastrzeżone Operatorowi ze starej, żeby zmiana kanału przez model nie skasowała siły ani zgody doradcy.
func zachowajParametryOperatora(nowe json.RawMessage, stare string) json.RawMessage {
	var po, pn map[string]any
	if json.Unmarshal([]byte(stare), &po) != nil || json.Unmarshal(nowe, &pn) != nil {
		return nowe
	}
	zmieniono := false
	for _, klucz := range parametryKanaluTylkoOperatora {
		if wartosc, jest := po[klucz]; jest {
			pn[klucz] = wartosc
			zmieniono = true
		}
	}
	if !zmieniono {
		return nowe
	}
	zapis, err := json.Marshal(pn)
	if err != nil {
		return nowe
	}
	return zapis
}
