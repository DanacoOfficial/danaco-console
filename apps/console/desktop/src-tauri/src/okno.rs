//! Moduł otwiera jedyne okno natywne powłoki, niosące wkompilowany pakiet interfejsu,
//! bez adresu zapasowego ani rdzenia.

use tauri::{AppHandle, Manager, State, WebviewUrl, WebviewWindow, WebviewWindowBuilder};

use crate::settings::Ustawienia;

use crate::zamkniecie;

/// Etykieta okna głównego powłoki, jedynego okna natywnego aplikacji; ta sama wartość występuje w pliku uprawnień domyślnych aplikacji.
pub const ETYKIETA: &str = "glowne";

/// Tytuł okna głównego powłoki, widoczny na pasku systemu operacyjnego przy oknie oraz w jego własnej belce tytułowej.
pub const TYTUL: &str = "Danaco Console";

/// Otwiera okno główne powłoki z wkompilowanym pakietem interfejsu i wiąże jego zdarzenia systemowe z obsługą zamknięcia okna.
pub fn otworz(aplikacja: &AppHandle) -> tauri::Result<WebviewWindow> {
    /* Wskazanie rdzenia i sekret nawiązania wchodzą w stronę przed jej
    wczytaniem. Pytanie o nie komendą kazałoby stronie czekać, a okno wejścia
    stoi puste, dopóki nie dostanie odpowiedzi — animacja startowa nie
    miałaby kiedy stanąć. Sekret idzie tą samą drogą, bo gniazdo z rdzeniem
    otwiera strona, nie powłoka: rdzeń porównuje wartość przed uaktualnieniem
    gniazda (`transport/settings.go`, `ParametrSekretu`). */
    let ustawienia = aplikacja.try_state::<Ustawienia>();
    let wskazanie = ustawienia
        .as_ref()
        .and_then(|u: &State<'_, Ustawienia>| u.adres_rdzenia_http())
        .unwrap_or_default();
    let sekret = ustawienia
        .as_ref()
        .and_then(|u: &State<'_, Ustawienia>| u.sekret_nawiazania());
    let ekran = aplikacja.primary_monitor().ok().flatten().map(|monitor| {
        let skala = monitor.scale_factor();
        (
            f64::from(monitor.size().width) / skala,
            f64::from(monitor.size().height) / skala,
        )
    });
    let (poczatkowy, minimalny) = rozmiary_okna(ekran);
    let okno = WebviewWindowBuilder::new(aplikacja, ETYKIETA, WebviewUrl::default())
        .initialization_script(format!(
            "globalThis.DanacoAdresRdzenia = {};\nglobalThis.DanacoSekretNawiazania = {};",
            serde_json::to_string(&wskazanie).unwrap_or_else(|_| "\"\"".to_string()),
            serde_json::to_string(&sekret).unwrap_or_else(|_| "null".to_string())
        ))
        .title(TYTUL)
        // Okno wejścia ma stałe 1040×780 punktów i musi zmieścić się wraz
        // z pasem działań — bez tego Operator nie ma czym zatwierdzić
        // logowania. Minimum powłoki jest więc miarą tego okna, nie liczbą
        // dobraną z ręki.
        .inner_size(poczatkowy.0, poczatkowy.1)
        .min_inner_size(minimalny.0, minimalny.1)
        .resizable(true)
        // Belkę tytułową niesie samo okno aplikacji — wejściowe przed
        // uwierzytelnieniem i powłoka Centrum po nim — więc rama systemowa
        // stałaby nad nią drugi raz.
        .decorations(false)
        // Okno wstaje ukryte: mechanizm renderowania przeglądarki rysuje pierwszą klatkę dopiero po
        // wczytaniu strony, a widoczne od razu pokazywałoby do tego czasu białe
        // pole. Strona pokazuje je sama, pierwszą klatką ekranu startowego.
        .visible(false)
        .center()
        .build()?;

    let kopia = okno.clone();
    okno.on_window_event(move |zdarzenie| zamkniecie::obsluz(&kopia, zdarzenie));

    // Zegar awaryjny: okno pokazuje strona, więc awaria ładowania pakietu zostawiłaby
    // je ukryte z samą ikoną w zasobniku. Po zwłoce okno pokazuje powłoka.
    let awaryjne = okno.clone();
    std::thread::spawn(move || {
        std::thread::sleep(std::time::Duration::from_secs(10));
        if !awaryjne.is_visible().unwrap_or(true) {
            let _ = awaryjne.show();
        }
    });
    Ok(okno)
}

/// Rozmiar początkowy i minimalny okna w punktach logicznych: wzorcowe 1600×1000
/// i 1080×840, ale nie większe niż ekran główny (z zapasem na pasek zadań), bo okno
/// bez ramy systemowej, większe od ekranu, wypycha belkę i pas działań poza obszar.
fn rozmiary_okna(ekran: Option<(f64, f64)>) -> ((f64, f64), (f64, f64)) {
    const POCZATKOWY: (f64, f64) = (1600.0, 1000.0);
    const MINIMALNY: (f64, f64) = (1080.0, 840.0);
    const ZAPAS: (f64, f64) = (16.0, 64.0);
    const PODLOGA: (f64, f64) = (640.0, 480.0);
    match ekran {
        Some((szer, wys)) if szer > 0.0 && wys > 0.0 => {
            let dostepna = (
                (szer - ZAPAS.0).max(PODLOGA.0),
                (wys - ZAPAS.1).max(PODLOGA.1),
            );
            (
                (POCZATKOWY.0.min(dostepna.0), POCZATKOWY.1.min(dostepna.1)),
                (MINIMALNY.0.min(dostepna.0), MINIMALNY.1.min(dostepna.1)),
            )
        }
        _ => (POCZATKOWY, MINIMALNY),
    }
}

/// Przywraca okno główne powłoki z ukrycia w zasobniku systemowym i ustawia na nim uwagę systemu okienkowego.
pub fn pokaz(aplikacja: &AppHandle) {
    if let Some(okno) = aplikacja.get_webview_window(ETYKIETA) {
        let _ = okno.show();
        let _ = okno.unminimize();
        let _ = okno.set_focus();
    }
}

#[cfg(test)]
mod testy {
    use super::*;

    #[test]
    fn duzy_ekran_zostawia_wymiary_wzorcowe() {
        assert_eq!(
            rozmiary_okna(Some((2560.0, 1440.0))),
            ((1600.0, 1000.0), (1080.0, 840.0))
        );
        assert_eq!(rozmiary_okna(None), ((1600.0, 1000.0), (1080.0, 840.0)));
    }

    #[test]
    fn maly_ekran_przycina_okno_do_ekranu() {
        let (poczatkowy, minimalny) = rozmiary_okna(Some((1536.0, 864.0)));
        assert_eq!(poczatkowy, (1536.0 - 16.0, 864.0 - 64.0));
        assert_eq!(minimalny, (1080.0, 800.0));
        let (_, minimalny) = rozmiary_okna(Some((1280.0, 720.0)));
        assert_eq!(minimalny, (1080.0, 656.0));
    }
}
