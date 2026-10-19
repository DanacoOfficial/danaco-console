#!/usr/bin/env python3
"""Sprawdzian trwałości sesji bramki po przeładowaniu karty.

Powód istnienia: token sesji żył wyłącznie w zmiennej modułu, więc telefon,
który odrzucił kartę odłożoną w tle, wracał na bramkę logowania i gubił pracę.
Miara kodu tego nie widzi — widzi to wyłącznie przeładowanie okna po wejściu.

Sprawdzian idzie po wydaniu wystawionym pod adresem. Bez wskazania konta
pomija się, bo bez wejścia nie ma czego przeładowywać.
"""

import argparse
import os
import sys

# Kod wyjścia dla szczebla, którego nie było czym zmierzyć — patrz
# `sprawdzian-ukladu.py`. Drabina nie melduje pominięcia jako zdanego.
POMINIETY = 2


def main():
    rozbior = argparse.ArgumentParser(description=__doc__)
    rozbior.add_argument("--adres", default=os.environ.get("DANACO_ADRES_PROBY", ""),
                         help="adres wydania")
    rozbior.add_argument("--konto", default=os.environ.get("DANACO_KONTO_PROBY", ""),
                         help="konto Operatora, postać login:hasło; bezpieczniej zmienną "
                              "DANACO_KONTO_PROBY (argument widać w ps)")
    rozbior.add_argument("--brama", default=os.environ.get("DANACO_BRAMA_PROBY", ""),
                         help="poświadczenie bramy, postać login:hasło; bezpieczniej zmienną DANACO_BRAMA_PROBY")
    opcje = rozbior.parse_args()

    if not opcje.adres or not opcje.konto:
        print("sprawdzian sesji pominięty: bez --adres i --konto nie ma czego przeładować")
        return POMINIETY
    try:
        from playwright.sync_api import sync_playwright
    except ImportError:
        print("sprawdzian sesji pominięty: nie ma biblioteki playwright w tym interpreterze")
        return POMINIETY

    login, _, haslo = opcje.konto.partition(":")
    poswiadczenie = None
    if opcje.brama:
        b_login, _, b_haslo = opcje.brama.partition(":")
        poswiadczenie = {"username": b_login, "password": b_haslo}

    def ekran(pg):
        return pg.evaluate("""() => {
          const w = document.querySelector('[data-wejscie]');
          return w !== null && getComputedStyle(w).display !== 'none' ? 'wejscie' : 'rama';
        }""")

    usterki = []
    with sync_playwright() as p:
        br = p.chromium.launch(args=["--no-sandbox"] if os.geteuid() == 0 else [])
        # Telefon: emulacja dotyku i wąskiego ekranu, bo to na nim karta ginie.
        ctx = br.new_context(viewport={"width": 360, "height": 800}, is_mobile=True,
                             has_touch=True, locale="pl-PL", http_credentials=poswiadczenie,
                             user_agent="Mozilla/5.0 (Linux; Android 14; SM-S911B) AppleWebKit/537.36 "
                                        "(KHTML, like Gecko) Chrome/140.0.0.0 Mobile Safari/537.36")
        pg = ctx.new_page()
        pg.goto(opcje.adres, wait_until="domcontentloaded", timeout=60000)
        pg.wait_for_selector("#log-login", timeout=60000, state="attached")
        pg.wait_for_timeout(4000)
        pg.fill("#log-login", login)
        pg.fill("#log-haslo", haslo)
        pg.locator("button:text-is('Zaloguj się')").last.click(timeout=10000)
        pg.wait_for_timeout(9000)
        if ekran(pg) != "rama":
            print("sprawdzian sesji NIE przechodzi: wejście kontem się nie udało")
            ctx.close(); br.close()
            return 1

        # Przeładowanie karty to najbliższe temu, co robi telefon z kartą
        # odłożoną w tle: dokument wstaje od nowa, pamięć modułu ginie.
        pg.reload(wait_until="domcontentloaded")
        pg.wait_for_timeout(9000)
        po = ekran(pg)
        print(f"  po przeładowaniu karty: {po}")
        if po != "rama":
            usterki.append("po przeładowaniu karty okno wraca na bramkę — sesja nie przeżywa")

        # Druga karta tego samego pochodzenia: sesja trwała ma ją wpuścić,
        # sesja zwykła — nie, bo Operator wskazał ją jako związaną z kartą.
        druga = ctx.new_page()
        druga.goto(opcje.adres, wait_until="domcontentloaded", timeout=60000)
        druga.wait_for_timeout(9000)
        print(f"  druga karta: {ekran(druga)}")

        ctx.close()
        br.close()

    if usterki:
        print("\nsprawdzian sesji NIE przechodzi:")
        for u in usterki:
            print("  ✗", u)
        return 1
    print("\nsprawdzian sesji przechodzi")
    return 0


if __name__ == "__main__":
    sys.exit(main())
