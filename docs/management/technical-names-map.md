# Mapa nazw technicznych repozytorium danaco-console według słownika pojęć

| | |
|---|---|
| **Produkt** | Danaco Console |
| **Rodzaj** | Mapa zmiany nazw technicznych |
| **Producent** | Danaco Holding Group Sp. z o.o. |
| **Wersja** | v1.0 |
| **Status** | Projekt do zatwierdzenia przez Danaco Official |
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
- [5. Sprawy do potwierdzenia](#5-sprawy-do-potwierdzenia)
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
| most (serwer MCP) | serwer MCP; w identyfikatorach człon `SerwerMcp` (`NadanieMostu` → `NadanieSerweraMcp`, `mostyOkna` → `serweryMcpOkna`) | 59 / 572 | `core/most_mcp.go` → `mcp_servers.go`, `most_mcp_adres.go` → `mcp_servers_address.go`, `most_mcp_sciezka_test.go` → `mcp_servers_path_test.go`, `most_mcp_wybor.go` → `mcp_servers_selection.go`, `most_narzedzi.go` → `mcp_servers_tools.go`, `most_okna.go` → `mcp_servers_window.go`; `services/console/mcp-bridge/` → `services/console/desktop-mcp-server/`, `most_pulpit.py` → `desktop_mcp_server.py`, `uruchom-stdio.sh` → `start-stdio.sh` | rekomendacja |
| most (wiązanie okna z dokumentem tłumaczenia) | `PowiazanieTlumaczenia` (typ i metody repozytorium); tabela `most_tlumaczenia` bez zmiany | w liczbie wyżej | — | rekomendacja |
| silnik | według funkcji: mowa i wiedza `Silnik` → `Usluga`; `SilnikObrazu`, `SilnikPrzesiewu` → `UslugaObrazu`, `UslugaPrzesiewu`; `BrakSilnika` → `BrakUslugi`; `silnikKolejki` → `wykonawcaKolejki`; `silnikPrzegladarki` → `sterownikPrzegladarki`; silniki tłumaczenia i korekty → `dostawcy`; silniki obrazu i mowy (Real-ESRGAN, rembg, Piper, eSpeak) → `backend`; `silnikKontenerow` → `srodowiskoKontenerow` (container runtime) | 90 / 1497 | `mowa/silnik.go` → `service.go`, `wiedza/silnik.go` → `service.go`, `core/kolejka_silnik.go` → `queue_executor.go`, `core/przegladarka_silnik.go` → `browser_driver.go`, `core/adapter_modul_tlumaczenie_silniki.go` → `adapter_translation_providers.go`, `..._korekta_silniki.go` → `adapter_proofreading_providers.go`, `..._mowa_silnik.go` → `adapter_translation_speech_backend.go`, `core/adapter_narzedzia_obraz_model_silniki.go` → `adapter_image_model_backends.go`, `pomocniki/transkrypcja/silnik.py` → `transcriber.py`, `test_silnik.py` → `test_transcriber.py` | rekomendacja |
| straż, strażnik | `guard` (`StrazEksperta` → `GuardEksperta`, `strazPlikow` → `guardPlikow`, `strazSieci` → `guardSieci`) | 20 / 175 | `core/straz_eksperta.go` → `expert_guard.go` | rekomendacja |
| atrapa | `mock` (`rdzenAtrapa` → `rdzenMock`, `ATRAPA_*` → `MOCK_*`) | 27 / 152 | `zewnetrzne/tor_atrapa_test.go` → `nexus_mock_test.go` | rekomendacja |
| nakładka | `overlay` (`models.Nakladka` → `Overlay`, `NakladkaAod` → `OverlayAod`, `WyciszenieNakladki` → `WyciszenieOverlay`) | 77 / 960 | `core/tozsamosc_agenta_nakladka.go` → `agent_identity_overlay.go`, `injection/nakladka.go` → `overlay.go` | rekomendacja |
| uruchamiacz | `launcher` (`UruchamiaczOkien` → `LauncherOkien`) | 10 / 356 | `session/uruchamiacz.go` → `launcher.go`, `injection/uruchamiacz_okna.go` → `window_launcher.go` | rekomendacja |
| wtyczka | `plugin` (`WtyczkaAgenta` → `PluginAgenta`) | 31 / 349 | `dane/agent_wtyczki.go` → `agent_plugins.go` | rekomendacja |
| piaskownica | `sandbox` (`UruchomPiaskownice` → `UruchomSandbox`) | 8 / 31 | — | rekomendacja |
| sejf | magazyn poświadczeń: `SejfPoswiadczen` → `MagazynPoswiadczen`, `ZSejfem` → `ZMagazynemPoswiadczen`; klucz szyfrujący: `encryption.key` | 32 / 565 | `dane/sejf_poswiadczen.go` → `credential_store.go`, `sejf_klucz_inne.go` → `encryption_key_other.go`, `sejf_klucz_windows.go` → `encryption_key_windows.go` | rekomendacja; nazwa pliku danych w sprawie 5.4 |
| uprząż (sprawdzianu) | `fixture` (`uprzazWejscia` → `fixtureWejscia`) | 11 / 284 | — | do potwierdzenia (5.2) |
| przedsionek (okno środowiska) | do potwierdzenia (5.1) | 7 / 45 | `klient/src/wiazanie/przedsionek.ts` | do potwierdzenia |
| punkt przywracania | `rollback` (`PUNKT_PRZYWRACANIA` → `KATALOG_ROLLBACK` w skrypcie wdrożenia) | 1 | — | rekomendacja |
| przeprowadzka | `migration` w komentarzach („migracja katalogów 07.10.2026”) | 3 / 7 | — | rekomendacja |

## 3. Człony sprawdzane tylko w nazwach plików

Identyfikatory i treść bez zmiany (słownik 10.4 i 11.1).

| Dawna nazwa (człon) | Nazwa obowiązująca | Pliki |
|---|---|---|
| wdroz | `deploy` | `tools/console/wdroz.sh` → `deploy.sh`; `core/adapter_modul_aplikacje_wdrozenie.go` → `adapter_apps_deployment.go`, `..._wdrozenie_bieg.go` → `adapter_apps_deployment_run.go`; `dane/aplikacje_wdrozenia.go` → `apps_deployments.go` |
| gniazdo | `socket` | `klient/src/polaczenie/gniazdo.ts` → `socket.ts` |
| sekret | `secret` | `desktop/src-tauri/src/sekret.rs` → `secret.rs`; `core/adapter_modul_auth_sekret.go` → `adapter_auth_secret.go` |
| klucz | `key` | `core/adapter_modul_terminal_klucze.go` → `adapter_terminal_keys.go`; `core/walidacja_klucza_ustawienia.go` → `settings_key_validation.go` |
| poczta | `mail`; pakiet `internal/poczta` (skrzynki IMAP i SMTP) → `internal/mailbox`, bo `internal/mail` jest zajęty przez listy transakcyjne | `klient/src/wiazanie/assistant-poczta.ts` → `assistant-mail.ts`; `core/adapter_modul_poczta*.go` → `adapter_mail*.go` (5 plików); `core/handlers_poczta.go` → `handlers_mail.go`; `core/rejestracja_bez_poczty_test.go` → `registration_without_mail_test.go`; `core/skutek_znacznika_bez_poczty_test.go` → `marker_without_mail_effect_test.go`; `dane/poczta*.go` → `mail*.go` (4 pliki); `internal/poczta/` → `internal/mailbox/`; `docs/management/plan-rozbudowy-poczty.md` → `mail-expansion-plan.md` |
| powiadom | `notification` | `klient/src/model/powiadomienie.ts` → `notification.ts`; `klient/src/wiazanie/powiadomienia.ts` → `notifications.ts`; `core/adapter_centrum_powiadomien.go` → `adapter_notification_center.go`; `core/handlers_centrum_powiadomien.go` → `handlers_notification_center.go`; `core/skutek_centrum_powiadomien_test.go` → `notification_center_effect_test.go`; `dane/centrum_powiadomien.go` → `notification_center.go`; `dane/urzadzenia_powiadomien.go` → `notification_devices.go`; `zdalne/budzik_powiadomien.go` → `notification_wakeup.go`; `zdalne/nadajnik_powiadomien.go` → `notification_sender.go`; `zdalne/powiadomienia.go` → `notifications.go` |
| zaleznosci | `dependencies` | `core/adapter_modul_developer_zaleznosci.go` → `adapter_developer_dependencies.go`; `core/zaleznosci_wykaz_wydruk.go` (+ test) → `dependencies_list_print.go`; `core/zaleznosci_zewnetrzne.go` (+ test) → `external_dependencies.go`; `dane/workspace_zaleznosci.go` → `workspace_dependencies.go`; `docs/architektura/izolacja-i-zaleznosci.md` → `isolation-and-dependencies.md` |
| zdalne | `remote` | katalog i pakiet `internal/zdalne/` → `internal/remote/`, `zdalne.go` → `remote.go` |
| ustawienia | `settings` | `desktop/src-tauri/src/ustawienia.rs` → `settings.rs`; `klient/src/wiazanie/ustawienia-*.ts` → `settings-*.ts` (7 plików); `core/adapter_ustawienia.go` → `adapter_settings.go`; `dane/katalog_ustawien.go` → `settings_catalog.go`; `dane/ustawienia_osi.go` → `axis_settings.go`; `injection/ustawienia.go`, `konfiguracja/ustawienia.go`, `mowa/ustawienia.go`, `transport/ustawienia.go`, `wiedza/ustawienia.go` → `settings.go`; `konfig/zrodlo_ustawien.go` → `settings_source.go`; `docs/interfejs-uzytkownika/ustawienia.md` → `settings.md`; `witryna/media/okna/platformowe-ustawienia.png` → `platform-settings.png` |
| tor (przenośnia) | według funkcji: droga wykonania programów na danaco-nexus → `nexus`; tory procesu rdzenia → `role`; droga do hosta zdalnego → `route` | `zewnetrzne/tor*.go` (12 plików) → `nexus*.go`; `core/tor_programow_test.go` → `nexus_programs_test.go`; `core/tor_zywy_test.go`, `mowa/tor_zywy_test.go`, `wiedza/tor_zywy_test.go` → `nexus_live_test.go`; `mowa/tor_test.go`, `wiedza/tor_test.go` → `nexus_test.go`; `uruchomienie/tor.go` → `role.go`, `tor_wykonawczy.go` → `executor_role.go`; `zdalne/tor.go` → `remote/route.go` |
| kanał (przenośnia) | do potwierdzenia (5.3) | 15 plików `*kanal*` |
| zrzut | `screenshot` (funkcja: zrzut ekranu, nie zrzut bazy) | `core/adapter_modul_design_makiety_zrzut.go` → `adapter_design_mockup_screenshot.go`; `core/adapter_modul_przegladarka_zrzuty.go` → `adapter_browser_screenshots.go` |
| kopia | `copy` (funkcja: kopia sesji z oknami) | `core/adapter_sesje_kopia.go` → `adapter_session_copy.go` |
| ekran | `screen` | `tools/console/pomiar-ekranu.html` → `screen-measurement.html` |
| wydania | `export` dla wydania pracy Studia i Roundtable na zewnątrz (eksport); `releases` dla wykazu wydań | `core/adapter_modul_studio_wydanie*.go`, `..._roundtable_wydanie.go`, `..._roundtable_graf_wydanie.go`, `..._design_druk_wydania.go`, `..._design_zetony_wydanie.go`, `dane/roundtable_wydanie.go`, `core/skutek_wydania_studia_test.go`, `core/wydanie_formatu_test.go` → `*export*`; `witryna/wydania.json` w sprawie 5.4 |

## 4. Zmienne środowiskowe

Słownik 12.4: zmienne `DANACO_*` mają człony angielskie. Repozytorium niesie 58 zmiennych z członem polskim (inwentaryzacja w sprawie 5.3). Zmienne czytane tylko w repozytorium zmieniają się od razu. Zmienne ustawiane poza repozytorium (jednostki systemd w `danaco-config`, `packaging/drzewo/etc/danaco-console/srodowisko`, polecenia wydania) czyta rdzeń pod nazwą nową i dawną przez jedno wydanie.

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
| pozostałe zmienne z członem polskim | nazwa angielska według tej samej reguły; pełna lista w rewizji zmiennych |

## 5. Sprawy do potwierdzenia

| Nr | Sprawa | Rekomendacja |
|---|---|---|
| 5.1 | „przedsionek” to w słowniku środowisko staging, a w produkcie okno wejścia w środowisko pracy (TalkIn i pozostałe). | Okno produktu zostaje „przedsionkiem” w etykietach; w nazwach technicznych `environment-lobby` (`przedsionek.ts` → `environment-lobby.ts`, klasy CSS bez zmiany, bo pochodzą z `apps/console/design`). |
| 5.2 | „uprząż” sprawdzianu: słownik daje `test runner`, a funkcją jest zestaw rdzenia i połączenia zakładany dla sprawdzianu. | `fixture`. |
| 5.3 | „kanał” w produkcie to kanał modelu (dostawca i konto modelu); kontrakt nazywa go `channel`. Zakres zmiennych: wszystkie `DANACO_*` z członem polskim czy tylko z indeksu. | Pliki `*kanal*` → `*channel*`, identyfikatory bez zmiany; zmienne: wszystkie z członem polskim. |
| 5.4 | Wartości utrwalone: plik danych `poswiadczenia.sejf` u Operatorów, wykaz `witryna/wydania.json` czytany przez wydane powłoki i instalator z kanału pobrań, rodzaje listów (`list-04-reset-hasla`) zapisywane w bazie. | Bez zmiany w tej serii; przejście z odczytem nazwy dawnej w osobnym wydaniu. |

## 6. Wykonanie i kontrola

- Jedna rewizja na człon z rozdz. 2, jedna na grupę z rozdz. 3, jedna na zmienne. Pliki przenosi `git mv`.
- Po każdej rewizji: `gofmt -l`, `go build ./...`, `go vet ./...`, `go test -short ./...` w `apps/console`; `npm run typy`, `npm run budowanie`, `npm run kontrakt` w kliencie bez rozjazdu wytworów; `bash tools/console/drabina.sh szybka`.
- `git diff --stat` na `apps/console/server/internal/store` i `apps/console/shared/contract.json` pozostaje pusty.
- Stan „rekomendacja” zmienia się na „wykonane” w tej mapie w rewizji, która zmianę wykonuje.

---

*Koniec dokumentu. Mapa nazw technicznych repozytorium danaco-console — Specyfikacja docelowa, wersja 1.0, 2026-10-17.*

---
*Danaco Console · v1.0 · status Projekt do zatwierdzenia przez Danaco Official*
*© 2026 Danaco Holding Group Sp. z o.o. Wszelkie prawa zastrzeżone.*
