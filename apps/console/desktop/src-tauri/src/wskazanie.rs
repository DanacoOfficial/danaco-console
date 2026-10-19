//! Wskazanie rdzenia to czynność Operatora ustalająca serwer wdrożenia, na
//! którym stoi jego rdzeń, przyjmowana dopiero po udanej próbie połączenia.

use serde::Serialize;

use crate::rdzen::nasluch;
use crate::ustawienia::{
    Schemat, Ustawienia, Warstwa, ZMIENNA_HOST_RDZENIA, ZMIENNA_SCHEMAT_RDZENIA,
};

/// Stan wskazania oddawany interfejsowi, złożony ze schematu, hosta, portu,
/// gotowego adresu i warstwy pochodzenia.
#[derive(Clone, Debug, Serialize)]
pub struct Wskazanie {
    /// Schemat łącza z rdzeniem: `http` albo `https`.
    pub schemat: String,
    /// Serwer wdrożenia, na którym stoi rdzeń; brak, dopóki nie wskazano.
    pub host: Option<String>,
    /// Port nasłuchu rdzenia obowiązujący.
    pub port: u16,
    /// Adres złożony ze schematu, hosta i portu, gotowy dla warstwy połączenia.
    pub adres: Option<String>,
    /// Warstwa pochodzenia wskazania: brak, nastawy, środowisko albo wdrożenie.
    pub warstwa: String,
}

/// Odmowa wskazania niesie kod powodu do rozgałęzienia logiki oraz gotowe
/// zdanie do wyświetlenia w oknie.
#[derive(Clone, Debug, Serialize)]
pub struct Odmowa {
    /// Kod powodu: `wskazanie-puste`, `port-niepoprawny`, `schemat-nieznany`,
    /// `schemat-niezgodny`, `host-przypiety`, `host-niepoprawny`, `http-poza-petla-zwrotna`,
    /// `rdzen-nieosiagalny`, `zapis-nieudany`.
    pub powod: String,
    /// Zdanie dla Operatora: co się stało i co może zrobić.
    pub zdanie: String,
}

impl Odmowa {
    /// Składa odmowę z kodu powodu i zdania.
    pub(crate) fn nowa(powod: &str, zdanie: String) -> Self {
        Self {
            powod: powod.to_string(),
            zdanie,
        }
    }
}

/// Zwraca wskazanie rdzenia obowiązujące w tej chwili, złożone z ustawień
/// zapisanych trwale albo ze zmiennej środowiska.
pub fn biezace(ustawienia: &Ustawienia) -> Wskazanie {
    let wskazane = ustawienia.wskazanie();
    Wskazanie {
        schemat: ustawienia.schemat().nazwa().to_string(),
        host: wskazane.as_ref().map(|w| w.host.clone()),
        port: ustawienia.port(),
        adres: wskazane.as_ref().map(|w| w.adres_http()),
        warstwa: ustawienia.warstwa_wskazania().nazwa().to_string(),
    }
}

/// Przyjmuje wskazanie Operatora podane w dowolnej z obsługiwanych postaci
/// i sprawdza łączność przed trwałym zapisem, bo zapis przed próbą utrwaliłby
/// wskazanie, które nie działa.
pub fn wskaz(ustawienia: &Ustawienia, adres: &str) -> Result<Wskazanie, Odmowa> {
    let (schemat_podany, host, port_podany) = rozbierz(adres)?;
    sprawdz_host(&host)?;

    // Zmienna środowiska bije nastawy także dla hosta: zapis innego hosta nie
    // wszedłby w życie, a okno dostałoby „sukces" i połączyło się ze starym.
    if ustawienia.warstwa_wskazania() == Warstwa::Srodowisko {
        let przypiety = ustawienia.wskazanie().map(|w| w.host.to_ascii_lowercase());
        if przypiety.as_deref() != Some(host.to_ascii_lowercase().as_str()) {
            return Err(Odmowa::nowa(
                "host-przypiety",
                format!(
                    "Zmienna środowiska {ZMIENNA_HOST_RDZENIA} przypina serwer rdzenia, więc \
                     inny serwer nie wejdzie w życie. Zdejmij zmienną i uruchom powłokę ponownie."
                ),
            ));
        }
    }

    // Zmienna środowiska stoi nad nastawami zapisanymi, więc schemat inny niż
    // przypięty nią nie wszedłby w życie — odmowa zamiast zapisu bez skutku.
    if let (Some(podany), Some(przypiety)) = (schemat_podany, ustawienia.schemat_ze_srodowiska()) {
        if podany != przypiety {
            return Err(Odmowa::nowa(
                "schemat-niezgodny",
                format!(
                    "Zmienna środowiska {ZMIENNA_SCHEMAT_RDZENIA} przypina schemat „{}”, \
                     a wskazanie podaje „{}”. Zdejmij zmienną albo podaj sam adres serwera, \
                     bez przedrostka.",
                    przypiety.nazwa(),
                    podany.nazwa()
                ),
            ));
        }
    }

    let obowiazujacy = ustawienia.schemat();
    // Host bez przedrostka spoza tego urządzenia dostaje szyfrowane łącze, o ile
    // schematu nie przypięto zmienną środowiska — typowe „samo-nazwa-serwera"
    // nie kończy się odmową dla domyślnego, jawnego http.
    let schemat = schemat_podany.unwrap_or_else(|| {
        if obowiazujacy == Schemat::Http
            && !petla_zwrotna(&host)
            && ustawienia.schemat_ze_srodowiska().is_none()
        {
            Schemat::Https
        } else {
            obowiazujacy
        }
    });
    // Port bez wskazania: przy zmianie schematu port domyślny nowego schematu,
    // bo port poprzedniego (17870 albo 443) nie ma z nowym nic wspólnego.
    let port = port_podany.unwrap_or_else(|| {
        if schemat == obowiazujacy {
            ustawienia.port()
        } else {
            schemat.port_domyslny()
        }
    });

    // Hasło i token nie mogą iść jawnym tekstem poza urządzenie Operatora.
    if schemat == Schemat::Http && !petla_zwrotna(&host) {
        return Err(Odmowa::nowa(
            "http-poza-petla-zwrotna",
            format!(
                "Adres {host} leży poza tym urządzeniem, a „http://” nie szyfruje łącza. \
                 Podaj adres z przedrostkiem „https://”."
            ),
        ));
    }

    if !nasluch::odpowiada_pod(schemat, &host, port) {
        return Err(Odmowa::nowa(
            "rdzen-nieosiagalny",
            format!(
                "Pod adresem {}://{host}:{port} nikt nie odpowiada. Sprawdź nazwę serwera \
                 i port, upewnij się, że rdzeń tam pracuje, i wskaż adres ponownie.",
                schemat.nazwa()
            ),
        ));
    }

    ustawienia
        .zapisz_wskazanie(schemat, &host, port)
        .map_err(|zdanie| Odmowa::nowa("zapis-nieudany", zdanie))?;

    Ok(biezace(ustawienia))
}

/// Host ma być nazwą DNS albo adresem IP: bez znaków rozdzielających części
/// adresu (`@`, `/`, `#`, `?`, spacji), które zmieniłyby sens adresu w URL.
fn sprawdz_host(host: &str) -> Result<(), Odmowa> {
    let poprawny = !host.is_empty()
        && host.len() <= 253
        && host
            .chars()
            .all(|z| z.is_ascii_alphanumeric() || matches!(z, '.' | '-' | '_' | ':' | '%'));
    if poprawny {
        Ok(())
    } else {
        Err(Odmowa::nowa(
            "host-niepoprawny",
            format!("„{host}” nie jest nazwą serwera ani adresem IP. Podaj samą nazwę, bez znaków „@”, „/” i spacji."),
        ))
    }
}

/// Czy host to pętla zwrotna tego urządzenia (`localhost`, 127.0.0.0/8, `::1`).
fn petla_zwrotna(host: &str) -> bool {
    let h = host.to_ascii_lowercase();
    h == "localhost"
        || h.parse::<std::net::IpAddr>().map(|ip| ip.is_loopback()).unwrap_or(false)
}

/// Rozbiera wskazanie Operatora na schemat, host i port, przyjmując też adres
/// IPv6 w nawiasach. Schemat i port podane są brakiem, gdy wskazanie ich nie
/// niesie — rozstrzyga wtedy warstwa ustawień, nie ta funkcja.
fn rozbierz(adres: &str) -> Result<(Option<Schemat>, String, Option<u16>), Odmowa> {
    let adres = adres.trim();
    // Przedrostek zostaje rozpoznany, nie obcięty: schemat rozstrzyga o tym,
    // czy klient złoży adres gniazda `ws:`, czy `wss:`.
    let (schemat, reszta) = match adres.split_once("://") {
        Some((przedrostek, reszta)) => match Schemat::z_tekstu(przedrostek) {
            Some(schemat) => (Some(schemat), reszta),
            None => {
                return Err(Odmowa::nowa(
                    "schemat-nieznany",
                    format!(
                        "„{przedrostek}://” nie jest schematem, którym powłoka rozmawia \
                         z rdzeniem. Podaj adres z przedrostkiem „http://” albo „https://”, \
                         albo bez przedrostka."
                    ),
                ))
            }
        },
        None => (None, adres),
    };

    let bez_przedrostka = reszta.trim_end_matches('/').trim();
    if bez_przedrostka.is_empty() {
        return Err(Odmowa::nowa(
            "wskazanie-puste",
            "Podaj nazwę serwera wdrożenia, na którym stoi rdzeń.".to_string(),
        ));
    }

    // Adres IPv6 w nawiasach: dwukropki należą do adresu, port stoi za nawiasem.
    if let Some(koniec) = bez_przedrostka.strip_prefix('[') {
        let Some((host, reszta)) = koniec.split_once(']') else {
            return Err(Odmowa::nowa(
                "wskazanie-puste",
                "Adres w nawiasach kwadratowych jest niedomknięty — brakuje znaku „]”.".to_string(),
            ));
        };
        let port = match reszta.strip_prefix(':') {
            Some(tekst) => Some(port_z_tekstu(tekst)?),
            None => None,
        };
        return Ok((schemat, host.to_string(), port));
    }

    match bez_przedrostka.rsplit_once(':') {
        Some((host, tekst)) if !host.contains(':') => {
            Ok((schemat, host.to_string(), Some(port_z_tekstu(tekst)?)))
        }
        // Więcej niż jeden dwukropek bez nawiasów jest adresem IPv6 bez portu.
        Some(_) => Ok((schemat, bez_przedrostka.to_string(), None)),
        None => Ok((schemat, bez_przedrostka.to_string(), None)),
    }
}

/// Rozbiera port ze wskazania. Wartość spoza zakresu portów jest odmową, nie
/// cichym zastąpieniem wartością domyślną: Operator ma poprawić literówkę,
/// zamiast szukać, dlaczego okno łączy się nie tam, gdzie napisał.
fn port_z_tekstu(tekst: &str) -> Result<u16, Odmowa> {
    match tekst.trim().parse::<u16>() {
        Ok(port) if port > 0 => Ok(port),
        _ => Err(Odmowa::nowa(
            "port-niepoprawny",
            format!("„{tekst}” nie jest numerem portu. Podaj liczbę z zakresu od 1 do 65535."),
        )),
    }
}

#[cfg(test)]
mod testy {
    use super::*;

    #[test]
    fn nazwa_bez_portu_zostawia_rozstrzygniecie_ustawieniom() {
        assert_eq!(
            rozbierz("danaco-system").unwrap(),
            (None, "danaco-system".to_string(), None)
        );
    }

    #[test]
    fn przedrostek_zostaje_rozpoznany_a_ukosnik_nie_wchodzi_do_nazwy_hosta() {
        assert_eq!(
            rozbierz("http://danaco-system:18000/").unwrap(),
            (
                Some(Schemat::Http),
                "danaco-system".to_string(),
                Some(18000)
            )
        );
        assert_eq!(
            rozbierz("HTTPS://danaco-system/").unwrap(),
            (Some(Schemat::Https), "danaco-system".to_string(), None)
        );
    }

    #[test]
    fn schemat_spoza_rodziny_http_jest_odmowa() {
        assert_eq!(
            rozbierz("ftp://danaco-system").unwrap_err().powod,
            "schemat-nieznany"
        );
    }

    #[test]
    fn adres_ipv6_w_nawiasach_zachowuje_dwukropki() {
        assert_eq!(
            rozbierz("[2001:db8::7]:18000").unwrap(),
            (None, "2001:db8::7".to_string(), Some(18000))
        );
        assert_eq!(
            rozbierz("[2001:db8::7]").unwrap(),
            (None, "2001:db8::7".to_string(), None)
        );
    }

    #[test]
    fn adres_ipv6_bez_nawiasow_jest_calym_hostem() {
        assert_eq!(
            rozbierz("2001:db8::7").unwrap(),
            (None, "2001:db8::7".to_string(), None)
        );
    }

    #[test]
    fn wskazanie_puste_jest_odmowa() {
        assert_eq!(rozbierz("   ").unwrap_err().powod, "wskazanie-puste");
        assert_eq!(rozbierz("http://").unwrap_err().powod, "wskazanie-puste");
    }

    #[test]
    fn port_nieliczbowy_i_zerowy_sa_odmowa() {
        assert_eq!(
            rozbierz("danaco-system:port").unwrap_err().powod,
            "port-niepoprawny"
        );
        assert_eq!(
            rozbierz("danaco-system:0").unwrap_err().powod,
            "port-niepoprawny"
        );
        assert_eq!(
            rozbierz("danaco-system:70000").unwrap_err().powod,
            "port-niepoprawny"
        );
    }

    #[test]
    fn host_ze_znakami_rozdzielajacymi_jest_odmowa() {
        for zly in ["a@b", "a/b", "a b", "a#b", "a?b", ""] {
            assert_eq!(sprawdz_host(zly).unwrap_err().powod, "host-niepoprawny", "{zly:?}");
        }
        assert!(sprawdz_host("danaco-system.example").is_ok());
        assert!(sprawdz_host("2001:db8::7").is_ok());
    }

    #[test]
    fn petla_zwrotna_rozpoznana() {
        assert!(petla_zwrotna("localhost"));
        assert!(petla_zwrotna("127.0.0.1"));
        assert!(petla_zwrotna("::1"));
        assert!(!petla_zwrotna("10.0.0.5"));
        assert!(!petla_zwrotna("danaco-system"));
    }
}
