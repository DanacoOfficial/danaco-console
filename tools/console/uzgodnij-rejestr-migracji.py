#!/usr/bin/env python3
"""Doprowadzenie rejestru migracji bazy do linii repozytorium.

Baza wdrożenia `danaco-system` poszła inną linią numeracji: kroki 405-480 noszą
w niej nazwy, których repozytorium nie zna, a kroki 405-407 z repozytorium nie
mają w niej wpisu. Mechanizm guard rdzenia odmawia startu takiej bazy — słusznie, bo
numer sam tożsamości kroku nie dowodzi.

Skrypt zdejmuje wpisy obce, dokłada wpisy brakujące i — dla kroków, których
skutku w schemacie jeszcze nie ma — wykonuje ich treść. Zapisuje przy tym, co
zrobił, żeby dało się to sprawdzić po fakcie. Uruchamiać przy zatrzymanej
jednostce, po kopii bazy.
"""

import argparse
import datetime
import pathlib
import re
import sqlite3
import sys

KATALOG_MIGRACJI = pathlib.Path(__file__).resolve().parents[2] / "apps/console/server/internal/store"
WZOR = re.compile(r"^migracja_(\d+)_(.+)\.sql$")

# Błędy, które przy powtórnym wykonaniu kroku znaczą „to już jest", nie „nie da
# się". Krok wykonany na schemacie, który jego skutek nosi, ma prawo tak wołać.
JUZ_JEST = (
    "already exists",
    "duplicate column name",
    "no such index",
)


def kroki_repozytorium():
    kroki = {}
    for plik in sorted(KATALOG_MIGRACJI.glob("migracja_*.sql")):
        dopasowanie = WZOR.match(plik.name)
        if dopasowanie is None:
            continue
        kroki[int(dopasowanie.group(1))] = (dopasowanie.group(2), plik)
    if not kroki:
        sys.exit("nie znaleziono plików migracji w " + str(KATALOG_MIGRACJI))
    return kroki


def polecenia(tresc):
    """Dzieli treść kroku na polecenia. Średnik bywa wewnątrz literału i wewnątrz
    komentarza, więc podziałem rządzi `complete_statement`, nie znak."""
    bufor = ""
    for wiersz in tresc.splitlines(keepends=True):
        bufor += wiersz
        if sqlite3.complete_statement(bufor):
            if bufor.strip():
                yield bufor
            bufor = ""
    if bufor.strip():
        yield bufor


def wykonaj_tolerancyjnie(baza, tresc, dziennik):
    """Wykonuje treść kroku, przepuszczając odmowy znaczące „to już jest"."""
    for polecenie in polecenia(tresc):
        try:
            baza.execute(polecenie)
        except sqlite3.Error as blad:
            if any(znak in str(blad).lower() for znak in JUZ_JEST):
                dziennik.append(f"      pominięte (już jest): {str(blad)[:70]}")
                continue
            raise


def main():
    rozbior = argparse.ArgumentParser(description=__doc__)
    rozbior.add_argument("baza", help="ścieżka pliku bazy")
    rozbior.add_argument("--wykonaj", action="store_true",
                         help="bez tej flagi skrypt wyłącznie pokazuje, co by zrobił")
    opcje = rozbior.parse_args()

    kroki = kroki_repozytorium()
    najwyzszy_plik = max(kroki)
    # Baza otwierana przez URI: tryb ro w przebiegu próbnym, rw (bez tworzenia pliku)
    # przy zapisie. Zwykłe connect() tworzyłoby pusty plik dla błędnej ścieżki.
    sciezka = pathlib.Path(opcje.baza)
    if not sciezka.is_file():
        sys.exit("nie ma pliku bazy: " + str(sciezka))
    tryb = "rw" if opcje.wykonaj else "ro"
    baza = sqlite3.connect(f"{sciezka.resolve().as_uri()}?mode={tryb}", uri=True)
    baza.execute("PRAGMA foreign_keys = OFF")

    rejestr = {int(w): n for w, n in baza.execute("SELECT wersja, nazwa FROM migracja")}
    najwyzszy_wpis = max(rejestr) if rejestr else 0
    print(f"rejestr: {len(rejestr)} wpisów, najwyższy {najwyzszy_wpis}; "
          f"repozytorium: {len(kroki)} kroków, najwyższy {najwyzszy_plik}")

    obce = [(w, n) for w, n in rejestr.items() if w not in kroki or kroki[w][0] != n]
    brakujace = [w for w in sorted(kroki) if w <= najwyzszy_wpis and w not in rejestr]
    brakujace += [w for w, n in obce if w in kroki]
    brakujace = sorted(set(brakujace))

    print(f"\nwpisy obce do zdjęcia: {len(obce)}")
    for w, n in sorted(obce):
        print(f"   {w:>4}  {n}")
    print(f"\nkroki repozytorium bez wpisu, poniżej najwyższego wpisu: {len(brakujace)}")
    for w in brakujace:
        print(f"   {w:>4}  {kroki[w][0]}")

    if not opcje.wykonaj:
        print("\nprzebieg próbny — nic nie zapisano; powtórz z --wykonaj")
        return

    # Kopia przed zapisem wymuszona przez skrypt: drogą `.backup`, spójna także w trybie WAL.
    kopia_sciezka = sciezka.with_name(
        sciezka.name + ".przed-uzgodnieniem-" + datetime.datetime.now(datetime.timezone.utc).strftime("%Y%m%dT%H%M%SZ"))
    kopia = sqlite3.connect(kopia_sciezka)
    with kopia:
        baza.backup(kopia)
    kopia.close()
    print(f"\nkopia bazy przed zapisem: {kopia_sciezka}")

    dziennik = []
    with baza:
        for w, n in obce:
            baza.execute("DELETE FROM migracja WHERE wersja = ? AND nazwa = ?", (str(w), n))
            dziennik.append(f"   zdjęty wpis obcy {w} ({n})")
        for w in brakujace:
            nazwa, plik = kroki[w]
            dziennik.append(f"   krok {w} ({nazwa}): wykonanie treści")
            wykonaj_tolerancyjnie(baza, plik.read_text(encoding="utf-8"), dziennik)
            # Suma jest tymczasowa: rdzeń przelicza ją sam przy pierwszym starcie,
            # bo znacznik uzgodnienia sum poniżej zostaje zdjęty.
            baza.execute(
                "INSERT INTO migracja (wersja, nazwa, suma_kontrolna) VALUES (?, ?, ?)",
                (str(w), nazwa, "do-uzgodnienia"),
            )
            dziennik.append(f"   dopisany wpis {w} ({nazwa})")
        # Znacznik uzgodnienia sum schodzi: rdzeń ma przeliczyć sumy wszystkich
        # kroków zastosowanych, bo rejestr powstał tu na nowo.
        baza.execute("PRAGMA user_version = 0")
        try:
            baza.execute("DELETE FROM uzgodnienie_sum")
            dziennik.append("   zdjęty znacznik uzgodnienia sum (tabela)")
        except sqlite3.Error:
            dziennik.append("   znacznika uzgodnienia sum w tabeli nie było")
        dziennik.append("   PRAGMA user_version = 0")

    print("\nwykonane:")
    for wiersz in dziennik:
        print(wiersz)

    stan = baza.execute("PRAGMA integrity_check").fetchone()[0]
    naruszenia = baza.execute("PRAGMA foreign_key_check").fetchall()
    po = {int(w): n for w, n in baza.execute("SELECT wersja, nazwa FROM migracja")}
    rozjazd = [w for w, n in po.items() if w not in kroki or kroki[w][0] != n]
    print(f"\nspójność: {stan}; naruszeń więzów: {len(naruszenia)}; "
          f"wpisów po uzgodnieniu: {len(po)}; rozjazdów z repozytorium: {len(rozjazd)}")
    baza.close()
    if stan != "ok" or rozjazd:
        sys.exit("uzgodnienie nie domknęło rejestru")


if __name__ == "__main__":
    main()
