//! Moduł sprawdza prawo zapisu do katalogu docelowego próbą rzeczywistego zapisu
//! i odczytuje wolne miejsce na dysku, który ten katalog niesie — krok 4 kreatora
//! nie zgaduje, czy zapis się powiedzie, tylko go próbuje.

use crate::stan_maszyny;
use serde::Serialize;
use std::path::{Path, PathBuf};
use tauri::AppHandle;
use tauri_plugin_dialog::DialogExt;

/// Wynik sprawdzenia jednego katalogu docelowego: zapisywalność stwierdzona
/// próbą, nie założeniem, oraz wolne miejsce na dysku, który ten katalog niesie.
#[derive(Serialize, Clone, Debug)]
pub struct WynikKatalogu {
    pub sciezka: String,
    pub zapisywalny: bool,
    pub powod_odmowy: Option<String>,
    pub wolne_miejsce_bajty: Option<u64>,
}

/// Otwiera natywne okno wyboru katalogu i zwraca jego sprawdzenie; brak wyboru
/// (rezygnacja operatora) wraca jako `None`, nie jako usterka.
#[tauri::command]
pub async fn wybierz_katalog(aplikacja: AppHandle, tytul: String) -> Option<WynikKatalogu> {
    let (nadaj, mut odbierz) = tauri::async_runtime::channel(1);
    aplikacja
        .dialog()
        .file()
        .set_title(tytul)
        .pick_folder(move |wybor| {
            let _ = nadaj.blocking_send(wybor.map(|s| s.to_string()));
        });
    let sciezka = odbierz.recv().await.flatten()?;
    Some(sprawdz(&PathBuf::from(sciezka)))
}

/// Sprawdza podaną ścieżkę tekstową bez otwierania okna wyboru — użyte przy
/// odświeżeniu odczytu dla ścieżki proponowanej domyślnie.
#[tauri::command]
pub fn sprawdz_katalog(sciezka: String) -> WynikKatalogu {
    sprawdz(&PathBuf::from(sciezka))
}

fn sprawdz(sciezka: &Path) -> WynikKatalogu {
    let (zapisywalny, powod_odmowy) = probka_zapisu(sciezka);
    // Po próbie katalog docelowy i jego nowo założeni przodkowie już nie istnieją,
    // więc dysk mierzy się na najbliższym przodku, który stoi.
    let dysk = stan_maszyny::najblizszy_istniejacy(sciezka);
    let (wolne, _) = stan_maszyny::wolne_miejsce(&dysk);
    WynikKatalogu {
        sciezka: sciezka.display().to_string(),
        zapisywalny,
        powod_odmowy,
        wolne_miejsce_bajty: wolne,
    }
}

/// Próba zapisu jest jedynym wiarygodnym sprawdzeniem prawa do katalogu:
/// atrybuty systemu plików kłamią przy udziałach sieciowych i profilach
/// przekierowanych, próba zapisu — nie. Katalog nieistniejący jest tworzony
/// na czas próby i usuwany natychmiast po niej wraz z każdym przodkiem, który
/// powstał razem z nim, żeby sprawdzenie nie zostawiało śladu.
///
/// Ścieżka pusta albo względna jest odmową: sprawdzano by katalog bieżący
/// instalatora, a instalka NSIS dostaje `/D=` wyłącznie ścieżką bezwzględną.
fn probka_zapisu(sciezka: &Path) -> (bool, Option<String>) {
    if !sciezka.is_absolute() {
        return (
            false,
            Some("podaj ścieżkę bezwzględną, np. C:\\Users\\...".to_string()),
        );
    }
    // Katalogi, których jeszcze nie ma, od najgłębszego ku najpłytszemu.
    let mut do_usuniecia: Vec<&Path> = Vec::new();
    let mut biezacy = Some(sciezka);
    while let Some(katalog) = biezacy {
        if katalog.exists() {
            break;
        }
        do_usuniecia.push(katalog);
        biezacy = katalog.parent();
    }
    if let Err(blad) = std::fs::create_dir_all(sciezka) {
        sprzatnij_katalogi(&do_usuniecia);
        return (
            false,
            Some(format!("nie udało się utworzyć katalogu: {blad}")),
        );
    }
    let znacznik = sciezka.join(".danaco-sprawdzenie-zapisu");
    let wynik = match std::fs::write(&znacznik, b"") {
        Ok(()) => {
            let _ = std::fs::remove_file(&znacznik);
            (true, None)
        }
        Err(blad) => (false, Some(format!("odmowa zapisu: {blad}"))),
    };
    sprzatnij_katalogi(&do_usuniecia);
    wynik
}

/// Usuwa puste katalogi założone na czas próby; niepusty zostaje, bo ktoś
/// zdążył włożyć w niego własną rzecz.
fn sprzatnij_katalogi(katalogi: &[&Path]) {
    for katalog in katalogi {
        let _ = std::fs::remove_dir(katalog);
    }
}

#[cfg(test)]
mod testy {
    use super::*;

    fn katalog_probny(nazwa: &str) -> PathBuf {
        let sciezka = std::env::temp_dir().join(format!(
            "danaco-instalator-katalog-{}-{nazwa}",
            std::process::id()
        ));
        let _ = std::fs::remove_dir_all(&sciezka);
        sciezka
    }

    #[test]
    fn sciezka_pusta_i_wzgledna_sa_odmowa() {
        for zla in ["", "wzgledna", "./a/b"] {
            let (zapisywalny, powod) = probka_zapisu(Path::new(zla));
            assert!(!zapisywalny, "{zla:?}");
            assert!(powod.is_some(), "{zla:?}");
        }
    }

    #[test]
    fn nieistniejacy_katalog_glebszy_niz_jeden_poziom_nie_zostawia_sladu() {
        let korzen = katalog_probny("slad");
        let cel = korzen.join("a").join("b").join("c");
        let (zapisywalny, powod) = probka_zapisu(&cel);
        assert!(zapisywalny, "{powod:?}");
        assert!(!korzen.exists(), "próba zostawiła {}", korzen.display());
    }

    #[test]
    fn istniejacy_katalog_zostaje_nietkniety() {
        let korzen = katalog_probny("istniejacy");
        std::fs::create_dir_all(&korzen).unwrap();
        std::fs::write(korzen.join("cudzy.txt"), b"x").unwrap();
        let (zapisywalny, _) = probka_zapisu(&korzen);
        assert!(zapisywalny);
        assert!(korzen.join("cudzy.txt").exists());
        assert!(!korzen.join(".danaco-sprawdzenie-zapisu").exists());
        let _ = std::fs::remove_dir_all(&korzen);
    }
}
