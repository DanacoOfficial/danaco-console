# repositories/danaco-console/apps — aplikacje projektu

## Cel
Katalog `apps/` monorepo `danaco-console`: aplikacje projektu (`apps/<produkt>/<aplikacja>`).

## Kto korzysta
Budowa wydania (`deploy/steps/build`), sesje rozwoju.

## Wykaz
| Plik/katalog | Rola | Kto tworzy | Trwały |
|---|---|---|---|
| `README.md` | ten opis | Danaco Agent (G3) | tak |
| `console/` | produkt `console`: `.env.example`, `.gitignore`, `design/`, `desktop/`, `go.mod`, `go.sum`, `instalator/`, `klient/` (Danaco Console — klient: okno drogi wejscia, warstwa polaczenia i warstwa protokolu (package.json)), `packaging/`, `pomocniki/`, `przygotuj-drzewo.sh`, `scripts/` … | sesje rozwoju | tak |

## Sprzątanie
Zawartość zarządzana przez git; zmiany przez commit w repozytorium projektu. Pozycję spoza wykazu dopisuje ten, kto ją zakłada.
