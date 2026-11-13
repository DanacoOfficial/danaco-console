# Mapa nazw technicznych repozytorium danaco-console według słownika pojęć

| | |
|---|---|
| **Produkt** | Danaco Console |
| **Rodzaj** | Mapa zmiany nazw technicznych |
| **Producent** | Danaco Holding Group Sp. z o.o. |
| **Wersja** | v1.1 |
| **Status** | Zatwierdzona przez Danaco Official 2026-10-17; wykonana |
| **Data** | 2026-10-17 |

**Informacje szczegółowe dokumentu:**

| | |
|---|---|
| **Tytuł** | Mapa nazw technicznych repozytorium danaco-console |
| **Klasa dokumentu** | Specyfikacja docelowa |
| **Odbiorcy** | Danaco Official · Danaco Agent |
| **Przeznaczenie** | Wymienia nazwy plików, katalogów, identyfikatorów i zmiennych środowiskowych repozytorium, które niosą określenie z indeksu zakazanych określeń słownika pojęć, wraz z nazwą obowiązującą i stanem. |
| **Zakres** | Pliki i katalogi pod kontrolą wersji, identyfikatory kodu Go, TypeScript, Rust, Python i Bash, zmienne `DANACO_*`. |
| **Poza zakresem** | Nazwy komend, zdarzeń i pól kontraktu (`apps/console/shared/contract.json`); nazwy tabel i kolumn bazy oraz pliki `migracja_*.sql`; wartości zapisywane na dysku Operatora lub w bazie (rodzaje listów, nazwa pliku magazynu poświadczeń); nazwy własne; słowa dziedziny produktu (okno, środowisko TalkIn/WorkSpace/CodeStudio/MultitaskingAI, moduły); `apps/console/design/**`. |
| **Dokument nadrzędny** | Słownik pojęć serwerów danaco-server i danaco-nexus v1.1 (`danaco-server-config/rules/glossary.md`), rozdz. 10, 11, 13 |
| **Zasada nadrzędna** | Nazwę wyznacza funkcja rzeczy: zakazany człon zastępuje termin słownika albo nazwa według funkcji; wartość utrwalona u Operatora zmienia się tylko z przejściem, które czyta nazwę dawną. |

## Spis treści

- [1. Zasady stosowania](#1-zasady-stosowania)
- [2. Człony sprawdzane w nazwach i w treści](#2-człony-sprawdzane-w-nazwach-i-w-treści)
- [3. Człony sprawdzane tylko w nazwach plików](#3-człony-sprawdzane-tylko-w-nazwach-plików)
- [4. Zmienne środowiskowe](#4-zmienne-środowiskowe)
- [5. Sprawy rozstrzygnięte](#5-sprawy-rozstrzygnięte)
- [6. Wykonanie i kontrola](#6-wykonanie-i-kontrola)

## 1. Zasady stosowania

| Zasada | Wymóg |
|---|---|
| dwie klasy członów | słownik 11.1: człon z dopiskiem „(w nazwach technicznych)”, „(przenośnie)” albo „(kalki)” sprawdza się tylko w nazwach plików; pozostałe także w identyfikatorach, komentarzach i dokumentacji |
| nazwa pliku | po angielsku, małe litery; w Go i Pythonie podkreślenie, w TypeScripcie i dokumentach myślnik, jak w sąsiednich plikach; plik z zakazanym członem dostaje pełną nazwę angielską według funkcji |
| identyfikator | zakazany człon zastępuje termin obowiązujący, pozostałe człony zostają; odmiana polska członu przechodzi na człon nośny (`mostu` → `SerweraMcp`) |
| komentarz i dokument | termin obowiązujący w mianowniku albo jako dopełnienie rzeczownika polskiego (słownik 10.3: „środowisko sandbox”, „warstwa overlay”) |
| wartość utrwalona | nazwa zapisana w bazie, na dysku Operatora albo w wydanej powłoce zmienia się tylko z odczytem nazwy dawnej przez jedno wydanie |
| dawna nazwa | wyłącznie w kolumnie „dawna nazwa” tej mapy i w jednym miejscu kodu, które czyta nazwę dawną w okresie przejścia |

## 2. Człony sprawdzane w nazwach i w treści

Liczby z inwentaryzacji gałęzi `danaco_sessions/dreamy-allen-dn0xux` z 2026-10-17, bez `apps/console/design`.

| Dawna nazwa (człon) | Nazwa obowiązująca | Identyfikatory / wystąpienia | Pliki do zmiany nazwy | Stan |
|---|---|---|---|---|
| most (serwer MCP) | serwer MCP; w identyfikatorach człon `SerwerMcp` (`NadanieMostu` → `NadanieSerweraMcp`, `mostyOkna` → `serweryMcpOkna`) | 59 / 572 | `core/most_mcp.go` → `mcp_servers.go`, `most_mcp_adres.go` → `mcp_servers_address.go`, `most_mcp_sciezka_test.go` → `mcp_servers_path_test.go`, `most_mcp_wybor.go` → `mcp_servers_selection.go`, `most_narzedzi.go` → `mcp_servers_tools.go`, `most_okna.go` → `mcp_servers_window.go`; `services/console/mcp-bridge/` → `services/console/desktop-mcp-server/`, `most_pulpit.py` → `desktop_mcp_server.py`; `test_most_pulpit.py` → `test_desktop_mcp_server.py`; `uruchom-stdio.sh` bez zmiany (ścieżka zapisana w punktach dostępu, migracja 013) | wykonane |
| most (wiązanie okna z dokumentem tłumaczenia) | `PowiazanieTlumaczenia` (typ i metody repozytorium); tabela `most_tlumaczenia` bez zmiany | w liczbie wyżej | — | wykonane |
| silnik | według funkcji: mowa i wiedza `Silnik` → `Usluga`; `SilnikObrazu`, `SilnikPrzesiewu` → `UslugaObrazu`, `UslugaPrzesiewu`; `BrakSilnika` → `BrakUslugi`; `silnikKolejki` → `wykonawcaKolejki`; `silnikPrzegladarki` → `sterownikPrzegladarki`; silniki tłumaczenia i korekty → `dostawcy`; programy zewnętrzne (Real-ESRGAN, GFPGAN, rembg, Piper, eSpeak, tesseract) → `program` (`wolajProgram`, `programPiper`); `silnikKontenerow` → `srodowiskoKontenerow`; silnik wybudzeń → `koordynatorWybudzen`; warsztat danych → `systemBazy`; generowanie w Design → `model`; tryb i warstwy składania promptu → `injection` (`OverlayInjection`) | 90 / 1497 | `mowa/silnik.go` → `service.go`, `wiedza/silnik.go` → `service.go`, `core/kolejka_silnik.go` → `queue_executor.go`, `core/przegladarka_silnik.go` → `browser_driver.go`, `core/adapter_modul_tlumaczenie_silniki.go` → `adapter_translation_providers.go`, `..._korekta_silniki.go` → `adapter_proofreading_providers.go`, `..._mowa_silnik.go` → `adapter_translation_speech_program.go`, `core/adapter_narzedzia_obraz_model_silniki.go` → `adapter_image_model_programs.go`, `pomocniki/transkrypcja/silnik.py` → `transcriber.py`, `test_silnik.py` → `test_transcriber.py` | wykonane |
| straż, strażnik | `guard` (`StrazEksperta` → `GuardEksperta`, `strazPlikow` → `guardPlikow`, `strazSieci` → `guardSieci`) | 20 / 175 | `core/straz_eksperta.go` → `expert_guard.go`, `core/straz_bytow_konta.go` → `account_entities_guard.go`, `core/straz_sciezek_modelu.go` (+ test) → `model_paths_guard.go` | wykonane |
| atrapa | `mock` (`rdzenAtrapa` → `rdzenMock`, `ATRAPA_*` → `MOCK_*`) | 27 / 152 | `zewnetrzne/tor_atrapa_test.go` → `nexus_mock_test.go` | wykonane |
| nakładka | `overlay` (`models.Nakladka` → `Overlay`, `NakladkaAod` → `OverlayAod`, `WyciszenieNakladki` → `WyciszenieOverlay`) | 77 / 960 | `core/tozsamosc_agenta_nakladka.go` → `agent_identity_overlay.go`, `injection/nakladka.go` → `overlay.go` | wykonane |
| uruchamiacz | `launcher` (`UruchamiaczOkien` → `LauncherOkien`) | 10 / 356 | `session/uruchamiacz.go` → `launcher.go`, `injection/uruchamiacz_okna.go` → `window_launcher.go` | wykonane |
| wtyczka | `plugin` (`WtyczkaAgenta` → `PluginAgenta`) | 31 / 349 | `dane/agent_wtyczki.go` → `agent_plugins.go` | wykonane |
| piaskownica | `sandbox` (`UruchomPiaskownice` → `UruchomSandbox`) | 8 / 31 | — | wykonane |
| sejf | magazyn poświadczeń: `SejfPoswiadczen` → `MagazynPoswiadczen`, `ZSejfem` → `ZMagazynemPoswiadczen`; klucz szyfrujący: `encryption.key` | 32 / 565 | `dane/sejf_poswiadczen.go` → `credential_store.go`, `sejf_klucz_inne.go` → `encryption_key_other.go`, `sejf_klucz_windows.go` → `encryption_key_windows.go`, `sejf_wspolbieznosc_test.go` → `credential_store_concurrency_test.go`, `sejf_zapis_test.go` → `credential_store_write_test.go` | wykonane; nazwa pliku danych `poswiadczenia.sejf` bez zmiany (5.4) |
| uprząż (sprawdzianu) | `test runner` (`uprzazWejscia` → `testRunnerWejscia`; decyzja 5.2) | 11 / 284 | — | wykonane |
| przedsionek (okno środowiska) | nazwa pliku `environment-lobby`; identyfikatory, proza i etykiety bez zmiany (decyzja 5.1) | 7 / 45 | `klient/src/wiazanie/przedsionek.ts` → `environment-lobby.ts` | wykonane |
| punkt przywracania | `rollback` (`PUNKT_PRZYWRACANIA` → `KATALOG_ROLLBACK` w skrypcie wdrożenia) | 1 | — | wykonane |
| przeprowadzka | `migration` w komentarzach („migracja katalogów 07.10.2026”) | 3 / 7 | — | wykonane |

## 3. Człony sprawdzane tylko w nazwach plików

Identyfikatory i treść bez zmiany (słownik 10.4 i 11.1).

| Dawna nazwa (człon) | Nazwa obowiązująca | Pliki |
|---|---|---|
| wdroz | `deploy` | `tools/console/wdroz.sh` → `deploy.sh`; `core/adapter_modul_aplikacje_wdrozenie.go` → `adapter_apps_deployment.go`, `..._wdrozenie_bieg.go` → `adapter_apps_deployment_run.go`; `dane/aplikacje_wdrozenia.go` → `apps_deployments.go` |
| gniazdo | `socket` | `klient/src/polaczenie/gniazdo.ts` → `socket.ts`, `gniazdo.test.ts` → `socket.test.ts` |
| sekret | `secret` | `desktop/src-tauri/src/sekret.rs` → `secret.rs`; `core/adapter_modul_auth_sekret.go` → `adapter_auth_secret.go` |
| klucz | `key` | `core/adapter_modul_terminal_klucze.go` → `adapter_terminal_keys.go`; `core/walidacja_klucza_ustawienia.go` → `settings_key_validation.go`; `core/klucz_wciagniety_test.go` → `imported_key_test.go` |
| poczta | `mail`; pakiet `internal/poczta` (skrzynki IMAP i SMTP) → `internal/mailbox`, bo `internal/mail` jest zajęty przez listy transakcyjne | `klient/src/wiazanie/assistant-poczta.ts` → `assistant-mail.ts`; `core/adapter_modul_poczta*.go` → `adapter_mail*.go` (5 plików); `core/handlers_poczta.go` → `handlers_mail.go`; `core/rejestracja_bez_poczty_test.go` → `registration_without_mail_test.go`; `core/skutek_znacznika_bez_poczty_test.go` → `marker_without_mail_effect_test.go`; `core/adapter_modul_poczta_jawny_tekst_test.go` → `adapter_mail_plaintext_test.go`; `core/skutek_poczty_operatora_test.go` → `operator_mail_effect_test.go`; `dane/poczta_wyzwalacze_test.go` → `mail_triggers_test.go`; `internal/poczta/poczta_test.go` → `internal/mailbox/mailbox_test.go`; `dane/poczta*.go` → `mail*.go` (4 pliki); `internal/poczta/` → `internal/mailbox/`; `docs/management/plan-rozbudowy-poczty.md` bez zmiany (nazwy w `docs/` ustala Danaco Official, słownik 6.1) |
| powiadom | `notification` | `klient/src/model/powiadomienie.ts` → `notification.ts`; `klient/src/wiazanie/powiadomienia.ts` → `notifications.ts`; `core/adapter_centrum_powiadomien.go` → `adapter_notification_center.go`; `core/handlers_centrum_powiadomien.go` → `handlers_notification_center.go`; `core/skutek_centrum_powiadomien_test.go` → `notification_center_effect_test.go`; `dane/centrum_powiadomien.go` → `notification_center.go`; `dane/urzadzenia_powiadomien.go` → `notification_devices.go`; `zdalne/budzik_powiadomien.go` → `notification_wakeup.go`; `zdalne/nadajnik_powiadomien.go` → `notification_sender.go`; `zdalne/powiadomienia.go` → `notifications.go`; `dane/urzadzenia_powiadomien_konta_test.go` → `notification_devices_account_test.go`; `zdalne/powiadomienia_konta_test.go` → `remote/notifications_account_test.go` |
| zaleznosci | `dependencies` | `core/adapter_modul_developer_zaleznosci.go` → `adapter_developer_dependencies.go`; `core/zaleznosci_wykaz_wydruk.go` (+ test) → `dependencies_list_print.go`; `core/zaleznosci_zewnetrzne.go` (+ test) → `external_dependencies.go`; `dane/workspace_zaleznosci.go` → `workspace_dependencies.go`; `docs/architektura/izolacja-i-zaleznosci.md` bez zmiany (słownik 6.1) |
| zdalne | `remote` | katalog i pakiet `internal/zdalne/` → `internal/remote/`, `zdalne.go` → `remote.go` |
| ustawienia | `settings` | `desktop/src-tauri/src/ustawienia.rs` → `settings.rs`; `klient/src/wiazanie/ustawienia-*.ts` → `settings-*.ts` (7 plików); `core/adapter_ustawienia.go` → `adapter_settings.go`; `dane/katalog_ustawien.go` → `settings_catalog.go`; `dane/ustawienia_osi.go` → `axis_settings.go`; `injection/ustawienia.go`, `konfiguracja/ustawienia.go`, `mowa/ustawienia.go`, `transport/ustawienia.go`, `wiedza/ustawienia.go` → `settings.go`; `konfig/zrodlo_ustawien.go` → `settings_source.go`; `docs/interfejs-uzytkownika/ustawienia.md` bez zmiany (słownik 6.1); `witryna/media/okna/platformowe-ustawienia.png` → `platform-settings.png`; `transport/ustawienia_test.go` → `settings_test.go` |
| tor (przenośnia) | według funkcji: droga wykonania programów na danaco-nexus → `nexus`; tory procesu rdzenia → `role`; droga do hosta zdalnego → `route` | `zewnetrzne/tor*.go` (12 plików) → `nexus*.go`; `core/tor_programow_test.go` → `nexus_programs_test.go`; `core/tor_zywy_test.go`, `mowa/tor_zywy_test.go`, `wiedza/tor_zywy_test.go` → `nexus_live_test.go`; `mowa/tor_test.go`, `wiedza/tor_test.go` → `nexus_test.go`; `uruchomienie/tor.go` → `role.go`, `tor_wykonawczy.go` → `executor_role.go`; `zdalne/tor.go` → `remote/route.go`; `zewnetrzne/tor_wiersz_test.go` → `nexus_line_test.go`, `tor_klient_rozdaj_test.go` → `nexus_client_dispatch_test.go`, `uruchomienie/tor_wiersz_test.go` → `executor_role_line_test.go` |
| kanał (przenośnia) | `channel` w nazwach plików; identyfikatory bez zmiany (decyzja 5.3) | 15 plików `*kanal*` → `*channel*`; `klient/src/protokol/kanal.test.ts` → `channel.test.ts`, `core/adapter_kanaly_adres_test.go` → `adapter_channels_address_test.go`, `core/adapter_kanaly_zasieg.go` (+ test) → `adapter_channels_scope.go` |
| zrzut | `screenshot` (funkcja: zrzut ekranu, nie zrzut bazy) | `core/adapter_modul_design_makiety_zrzut.go` → `adapter_design_mockup_screenshot.go`; `core/adapter_modul_przegladarka_zrzuty.go` → `adapter_browser_screenshots.go` |
| kopia | `copy` (funkcja: kopia sesji z oknami) | `core/adapter_sesje_kopia.go` → `adapter_session_copy.go` |
| ekran | `screen` | `tools/console/pomiar-ekranu.html` → `screen-measurement.html` |
| wydania | `export` dla wydania pracy Studia i Roundtable na zewnątrz (eksport); `releases` dla wykazu wydań | `core/adapter_modul_studio_wydanie*.go`, `..._roundtable_wydanie.go`, `..._roundtable_graf_wydanie.go`, `..._design_druk_wydania.go`, `..._design_zetony_wydanie.go`, `dane/roundtable_wydanie.go`, `core/skutek_wydania_studia_test.go`, `core/wydanie_formatu_test.go` → `*export*`; `witryna/wydania.json` w sprawie 5.4 |

## 4. Zmienne środowiskowe

Słownik 12.4: zmienne `DANACO_*` mają człony angielskie. Repozytorium niesie 58 zmiennych z członem polskim (inwentaryzacja w sprawie 5.3). Wszystkie zmieniły się w repozytorium w jednej rewizji. Zmienne ustawiane poza repozytorium (jednostki systemd w `danaco-config`, `packaging/drzewo/etc/danaco-console/srodowisko`, polecenia wydania) czyta rdzeń pod nazwą nową, a gdy jej brak, pod dawną (pakiet `envvars`), do czasu przejścia `danaco-config` na nazwy obowiązujące. Skrypty składania instalek i wdrożenia czytają tylko nazwy obowiązujące.

| Dawna nazwa | Nazwa |
|---|---|
| `DANACO_MOST_TRYB`, `DANACO_MOST_KORZENIE`, `DANACO_MOST_SKRYPT`, `DANACO_MOST_LIMIT` | `DANACO_MCP_SERVER_MODE`, `DANACO_MCP_SERVER_ROOTS`, `DANACO_MCP_SERVER_SCRIPT`, `DANACO_MCP_SERVER_LIMIT` |
| `DANACO_SILNIK_KONTENEROW` | `DANACO_CONTAINER_RUNTIME` |
| `DANACO_HOST_WDROZENIA`, `DANACO_PORT_WDROZENIA`, `DANACO_SCHEMAT_WDROZENIA` | `DANACO_DEPLOY_HOST`, `DANACO_DEPLOY_PORT`, `DANACO_DEPLOY_SCHEME` |
| `DANACO_KANAL_UZYTKOWNIK`, `DANACO_KANAL_HASLO` | `DANACO_RELEASE_CHANNEL_USER`, `DANACO_RELEASE_CHANNEL_PASSWORD` |
| `DANACO_SEKRET_NAWIAZANIA`, `DANACO_NADAWCA_SEKRET` | `DANACO_HANDSHAKE_SECRET`, `DANACO_SENDER_SECRET` |
| `DANACO_NADAWCA_HOST`, `_ADRES`, `_UZYTKOWNIK`, `_NAZWA`, `_STARTTLS` | `DANACO_SENDER_HOST`, `_ADDRESS`, `_USER`, `_NAME`, `_STARTTLS` (`DANACO_SENDER_PORT` już obowiązuje) |
| `DANACO_POCZTA_IMAP`, `_IMAP_PORT`, `_SMTP`, `_SMTP_PORT`, `_ADRES`, `_UZYTKOWNIK` | `DANACO_MAIL_IMAP`, `_IMAP_PORT`, `_SMTP`, `_SMTP_PORT`, `_ADDRESS`, `_USER` |
| `DANACO_TLS_KLUCZ`, `DANACO_TLS_CERTYFIKAT` | `DANACO_TLS_KEY`, `DANACO_TLS_CERTIFICATE` |
| `DANACO_KLUCZ_SPRAWDZIANU`, `DANACO_SPRAWDZIAN_KLUCZ_OBRAZOW` | `DANACO_TEST_KEY`, `DANACO_TEST_IMAGE_KEY` |
| `DANACO_MODELE`, `DANACO_KATALOG_MODELI`, `DANACO_KATALOG_WAG_TWARZY` | `DANACO_MODELS_DIR`, `DANACO_MODEL_DIR`, `DANACO_FACE_WEIGHTS_DIR` |
| `DANACO_ROLA`, `DANACO_RDZEN`, `DANACO_ADRES`, `DANACO_PODPIS`, `DANACO_WERSJA` | `DANACO_ROLE`, `DANACO_CORE`, `DANACO_ADDRESS`, `DANACO_SIGNING`, `DANACO_VERSION` |
| `DANACO_KATALOG_KLIENTA`, `DANACO_KATALOG_PROFILI`, `DANACO_KATALOG_WYDANIA` | `DANACO_CLIENT_DIR`, `DANACO_PROFILES_DIR`, `DANACO_RELEASE_DIR` |
| `DANACO_POCZTA_JAWNY_TEKST`, `DANACO_NADAWCA_PORT`, `DANACO_BRAMA_PROBY`, `DANACO_POBIERANIE_ADRESY_LOKALNE`, `DANACO_WYMAGAJ_WAG`, `DANACO_RENDER_KATALOG` (dodane po inwentaryzacji) | `DANACO_MAIL_PLAINTEXT`, `DANACO_SENDER_PORT`, `DANACO_TEST_GATE`, `DANACO_DOWNLOAD_LOCAL_ADDRESSES`, `DANACO_REQUIRE_WEIGHTS`, `DANACO_RENDER_DIR` |
| pozostałe zmienne z członem polskim | nazwa angielska według tej samej reguły; pełna tabela nazw dawnych w `apps/console/server/internal/envvars/envvars.go` |

## 5. Sprawy rozstrzygnięte

| Nr | Sprawa | Rozstrzygnięcie Danaco Official (2026-10-17) |
|---|---|---|
| 5.1 | „przedsionek” to w słowniku środowisko staging, a w produkcie okno wejścia w środowisko pracy (TalkIn i pozostałe). | Okno produktu zostaje „przedsionkiem” w etykietach, identyfikatorach i prozie; nazwa pliku `environment-lobby.ts`; klasy CSS bez zmiany. |
| 5.2 | „uprząż” sprawdzianu: słownik daje `test runner`, a funkcją jest zestaw rdzenia i połączenia zakładany dla sprawdzianu. | `test runner` (termin słownika). |
| 5.3 | „kanał” w produkcie to kanał modelu (dostawca i konto modelu); kontrakt nazywa go `channel`. Zakres zmiennych: wszystkie `DANACO_*` z członem polskim czy tylko z indeksu. | Pliki `*kanal*` → `*channel*`, identyfikatory bez zmiany; zmienne: wszystkie z członem polskim (67). |
| 5.4 | Wartości utrwalone: plik danych `poswiadczenia.sejf` u Operatorów, wykaz `witryna/wydania.json` czytany przez wydane powłoki i instalator z kanału pobrań, rodzaje listów (`list-04-reset-hasla`) zapisywane w bazie. | Bez zmiany w tej serii; przejście z odczytem nazwy dawnej w osobnym wydaniu. Dotyczy też `sejf.klucz` i `uruchom-stdio.sh`. |

## 6. Wykonanie i kontrola

- Rewizje na gałęzi `danaco_sessions/dreamy-allen-dn0xux`: jedna na człon albo grupę członów z rozdz. 2, jedna na pliki z rozdz. 3, jedna na pakiety `mailbox` i `remote`, jedna na zmienne, następnie proza komentarzy i dokumentów. Pliki przenosi `git mv`.
- Po każdej rewizji przechodzą `gofmt -l`, `go build ./...`, `go vet ./...` i `go test -short ./...` w `apps/console` oraz `npm run typy` w kliencie; świeżość wytworów kontraktu i `bash tools/console/drabina.sh szybka` na końcu serii.
- Identyfikatory zmieniały narzędzia działające na tokenach (Go: `go/scanner`; TypeScript i JavaScript: lekser pomijający komentarze, ciągi i wyrażenia regularne), więc komentarze i literały nie zmieniały się przy zmianie kodu.
- Proza komentarzy zmieniała się bez zmiany kodu: strumień tokenów bez komentarzy w każdym zmienionym pliku kodu jest identyczny z poprzednią rewizją.
- `git diff` na migracjach `apps/console/server/internal/store/migracja_*.sql` i na `apps/console/shared/contract.json` jest pusty.
- Powłoki Tauri nie dało się sprawdzić `cargo check` na maszynie wykonawczej (brak bibliotek GTK i kompilatora C dla mingw); moduły Rust przeszły parsowanie `rustfmt`.
---

*Koniec dokumentu. Mapa nazw technicznych repozytorium danaco-console — Specyfikacja docelowa, wersja 1.1, 2026-10-17.*

---
*Danaco Console · v1.1 · status zatwierdzona i wykonana*
*© 2026 Danaco Holding Group Sp. z o.o. Wszelkie prawa zastrzeżone.*
