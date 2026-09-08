-- Nastawy pracy Studia należą do konta Operatora, nie do instalacji.
--
-- `nastawa_pracy_studio` niesie wybór Operatora: odstęp autozapisu, zasadę
-- wygasania kopii, tryb powierzchni, tryb widoku, skalę, linijki, przybornik.
-- Wiersz adresowany jest napisem okna, a napis okna przychodzi od klienta i jest
-- wspólny między kontami: dwa konta pracujące w oknie o tej samej nazwie
-- trafiały w jeden wiersz. Drugi Operator widział skalę i odstęp pierwszego,
-- a własnym zapisem nadpisywał cudzy.
--
-- ── Granica: co należy do konta, a co do instalacji ──────────────────────────
-- Do konta należy to, czym Operator urządza sobie pracę i co drugi Operator
-- ustawiłby inaczej, nie odbierając niczego pierwszemu: wygląd okna, skala,
-- linijki, autozapis, zasada wygasania kopii. Do instalacji należy to, co
-- opisuje maszynę i jest jedno na proces: adres nasłuchu, wymóg logowania
-- bramki, katalogi wag modeli leżących na dysku — dwie wartości naraz nie mają
-- tam sensu, bo proces jest jeden i dysk jest jeden. Nastawa pracy Studia jest
-- pierwszego rodzaju.
--
-- Nastawy rodziny `config.*` (tabela `ustawienie`) granicę mają od kroku 484
-- i domkniętą jednoznaczność od kroku 491; ten krok domyka jedyną tabelę nastaw,
-- która wskazania konta nie miała.
--
-- ── Dlaczego wskazanie własne dostaje cała tabela ────────────────────────────
-- Krok 484 zostawiał bez wskazania wiersz wiszący na korzeniu kluczem obcym:
-- granicę dziedziczy drogą po tym kluczu. Tutaj korzeń ma wyłącznie wiersz
-- dokumentu (`dokument_studio`), a wiersz samego okna nie ma żadnego. Granica
-- trzymająca w jednym wierszu, a puszczająca w sąsiednim, nie jest granicą,
-- więc wskazanie dostają oba rodzaje wierszy i zapytania zawężają się jednym
-- warunkiem.
--
-- Kolumna dopuszcza NULL i nie ma klucza obcego — wzorem kroku 484. Wiersz
-- dokumentu odzyskuje konto z `dokument_studio.konto_id`, wiersz samego okna
-- nie ma skąd, więc zostaje pusty i czyta się jako konto najstarsze.
--
-- Jednoznaczność stoi na dwóch wskaźnikach częściowych, a nie na więzie
-- wbudowanym w tabelę, więc przebudowy nie ma: wskaźniki zakłada się na nowo
-- z kontem w kluczu, wzorem kroku 496.

ALTER TABLE nastawa_pracy_studio ADD COLUMN konto_id INTEGER;

UPDATE nastawa_pracy_studio
   SET konto_id = (SELECT d.konto_id FROM dokument_studio d
                    WHERE d.id = nastawa_pracy_studio.dokument_id)
 WHERE dokument_id IS NOT NULL;

DROP INDEX IF EXISTS idx_nastawa_pracy_studio_dokument;
DROP INDEX IF EXISTS idx_nastawa_pracy_studio_okno;

CREATE UNIQUE INDEX idx_nastawa_pracy_studio_dokument
    ON nastawa_pracy_studio (okno, dokument_id, COALESCE(konto_id, 0))
    WHERE dokument_id IS NOT NULL;

CREATE UNIQUE INDEX idx_nastawa_pracy_studio_okno
    ON nastawa_pracy_studio (okno, COALESCE(konto_id, 0))
    WHERE dokument_id IS NULL;
