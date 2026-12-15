# Danaco Console: Przegląd architektury

Schemat pokazuje główne części produktu i kierunek żądań. Pomija hosty, adresy i szczegóły realizacji. Opis części zawiera [wersja angielska](architecture.md).

```mermaid
flowchart LR
    U([Użytkownik])
    C0["Powłoka desktopowa"]
    C1["Interfejs"]
    C2["Rdzeń"]
    C3["Narzędzia pulpitu"]
    U --> C0
    C0 --> C1
    C0 --> C2
    C0 --> C3
```

Części produktu:

- Powłoka desktopowa
- Interfejs
- Rdzeń
- Narzędzia pulpitu
