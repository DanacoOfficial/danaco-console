<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset=".github/assets/banner-dark.png">
  <img src=".github/assets/banner.png" alt="Danaco Console" width="100%">
</picture>
</p>

> **About.** Danaco Console: hybrid application for working with AI models — Go core, TypeScript interface, Tauri 2 shell. Part of [Danaco Official](https://github.com/DanacoOfficial), owned by Danaco Holding Group sp. z o.o. The documentation below is written in Polish.

# Danaco Console

Aplikacja hybrydowa do pracy z modelami AI: rdzeń w Go, interfejs w TypeScripcie,
powłoka desktopowa na Tauri 2. Wydawana jako instalator dla Windows i Linux.

## Budowa repozytorium

Monorepo w układzie `apps/<produkt>/<aplikacja>`, `services/<produkt>/<usługa>`,
`tools/<produkt>`, `deploy/`, `docs/`.

| Katalog | Zawartość |
| --- | --- |
| `apps/console/server` | Rdzeń w Go — logika, magazyn SQLite, migracje schematu |
| `apps/console/klient` | Interfejs w TypeScripcie (Vite) |
| `apps/console/desktop` | Powłoka Tauri 2 pakująca rdzeń i interfejs |
| `apps/console/instalator` | Instalator wydania |
| `apps/console/shared` | Kontrakt komunikacji i wytworzone z niego wiązania |
| `apps/console/witryna` | Witryna produktu |
| `apps/console/design` | Warstwa projektowa: marka, okna, zasoby |
| `apps/console/packaging`, `apps/console/scripts` | Pakiet serwera `.deb` i skrypty składania instalek |
| `services/console/desktop-mcp-server` | Serwer MCP pulpitu uruchamiany na danaco-kvm-gra2 przez SSH |
| `tools/console` | Drabina weryfikacji, validatory dyscypliny, skrypty wdrożenia i terenów |
| `deploy` | Przepis wydania dla `danaco-managed-deploy --project` |
| `docs` | Dokumentacja: architektura, moduły, instalacja, licencja |
| `docs/management` | Prowadzenie budowy: rejestr decyzji, plany, rejestr terenów |

## Kontrakt jako źródło prawdy

Nazwy komend, zdarzeń, kodów błędów i kształt koperty żyją wyłącznie
w `apps/console/shared/contract.json`. Wiązania dla obu stron powstają z niego
generatorem — ręczna zmiana wytworu jest błędem:

```bash
node apps/console/shared/gen/generate.mjs
```

Generator wytwarza `contract.go`, `contract.ts` oraz rejestr komend klienta.
Świeżości tych wytworów pilnuje sprawdzian `apps/console/shared/swiezosc_generatu_test.go`
oraz szczebel drabiny weryfikacji.

## Weryfikacja

```bash
bash tools/console/drabina.sh szybka
```

Tryb `szybka` obejmuje format, budowę, dyscyplinę kodu i świeżość kontraktu;
tryb `pelna` dokłada sprawdziany rdzenia i klienta. Drabinę uruchamia też hook
`pre-commit` z katalogu `.githooks`, włączany poleceniem:

```bash
git config core.hooksPath .githooks
```

## Licencja

Oprogramowanie własnościowe. Warunki korzystania określa [docs/LICENSE.md](docs/LICENSE.md).
Publikacja kodu w tym repozytorium nie przenosi żadnych praw ani nie udziela
licencji na użycie, zwielokrotnianie czy tworzenie opracowań.

---

© Danaco Holding Group. Wszelkie prawa zastrzeżone.
