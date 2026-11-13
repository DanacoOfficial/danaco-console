# danaco-console/repository/services — usługi projektu

## Cel
Katalog `services/` monorepo `danaco-console`: usługi projektu (`services/<produkt>/<usługa>`) uruchamiane z wydania przez `environments/<etap>/current`.

## Kto korzysta
Jednostki systemd ze źródłem w `danaco-config` (`danaco-server-config/systemd/server`), budowa wydania (`deploy/steps/build`).

## Wykaz
| Plik/katalog | Rola | Kto tworzy | Trwały |
|---|---|---|---|
| `README.md` | ten opis | Danaco Agent (G3) | tak |
| `console/` | produkt `console`: `desktop-mcp-server/` | sesje rozwoju | tak |

## Sprzątanie
Zawartość zarządzana przez git; zmiany przez commit w repozytorium projektu. Pozycję spoza wykazu dopisuje ten, kto ją zakłada.
