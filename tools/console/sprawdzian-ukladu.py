#!/usr/bin/env python3
"""Sprawdzian układu i cyklu życia okna — szczebel drabiny mierzący to, czego
budowa i kontrola typów nie widzą.

Powód istnienia: wszystkie pięć wad zgłoszonych przez Właściciela — brak układu
na telefonie, nakładające się prostokąty, elementy poza polem widzenia, utrata
sesji po powrocie z tła i martwe przyciski — stało w produkcie, gdy `go build`,
`go vet`, `gofmt` i `tsc --noEmit` przechodziły czysto. Miara kodu ich nie
dosięga; dosięga je pomiar zachowania okna.

Sprawdzian idzie po wydaniu wystawionym pod adresem. Pakiet otwarty z pliku
nie jest podstawą pomiaru: jeden dokument niesie wszystkie okna produktu i bez
rdzenia żadne z nich nie schodzi, więc miara zgłasza nakładki między oknami,
których w działającym wydaniu nie ma obok siebie.
"""

import argparse
import json
import os
import pathlib
import secrets
import sys

# Kod wyjścia dla szczebla, którego nie było czym zmierzyć. Drabina odróżnia go
# od zdanego: szczebel pominięty zgłoszony jako zdany to zielona miara bez
# pomiaru, a właśnie takie miary przepuściły pięć wad Właściciela.
POMINIETY = 2

# Próg obszaru roboczego z kryterium odbioru 6.6.2: okno oddające pracy mniej
# niż tyle wysokości ekranu oddaje ekran obudowie zamiast treści.
OBSZAR_ROBOCZY_MIN = 55

# Konto sondy powstaje raz, drogą rejestracji produktu, i wraca do niego każdy
# kolejny bieg. Poświadczenie stoi poza repozytorium.
PLIK_KONTA = pathlib.Path.home() / ".config" / "danaco" / "sonda-ukladu.json"


def poswiadczenieSondy():
    if PLIK_KONTA.exists():
        return json.loads(PLIK_KONTA.read_text()), False
    znak = secrets.token_hex(4)
    # Rejestracja żąda czterech warunków naraz: długości, obu wielkości liter,
    # cyfry i znaku specjalnego. Losowy ciąg spełnia je tylko przypadkiem.
    haslo = ("Sonda" + secrets.token_hex(6) + "!" + secrets.choice("0123456789"))
    dane = {"login": f"sonda-{znak}", "email": f"sonda-{znak}@danaco-group.pl",
            "haslo": haslo}
    PLIK_KONTA.parent.mkdir(parents=True, exist_ok=True)
    # Plik powstaje od razu z prawami 0600: write_text + chmod zostawiałoby chwilę,
    # w której hasło czyta każdy użytkownik maszyny.
    deskryptor = os.open(PLIK_KONTA, os.O_WRONLY | os.O_CREAT | os.O_TRUNC, 0o600)
    with os.fdopen(deskryptor, "w") as plik:
        plik.write(json.dumps(dane, ensure_ascii=False, indent=1))
    PLIK_KONTA.chmod(0o600)
    return dane, True


def widoczny(pg, wybor):
    """Dokument niesie wszystkie odsłony przepływu naraz, a widoczna jest jedna."""
    return pg.locator(f"{wybor} >> visible=true").first


def naBramie(pg):
    return pg.evaluate("""() => [...document.querySelectorAll('.we-panel[data-widok]')]
        .some(e => { const r = e.getBoundingClientRect(); return r.width > 0 && r.height > 0; })""")


def zarejestruj(pg, dane):
    widoczny(pg, '[data-przelacz="rejestracja"]').click()
    pg.wait_for_timeout(1500)
    for pole, klucz in (("#rej-login", "login"), ("#rej-email", "email"),
                        ("#rej-haslo", "haslo"), ("#rej-haslo-2", "haslo")):
        widoczny(pg, pole).fill(dane[klucz])
    widoczny(pg, 'button[data-idz="kod"]').click()
    pg.wait_for_timeout(5000)


def zaloguj(pg, dane):
    widoczny(pg, '[data-przelacz="logowanie"]').click()
    pg.wait_for_timeout(1500)
    widoczny(pg, "#log-login").fill(dane["login"])
    widoczny(pg, "#log-haslo").fill(dane["haslo"])
    widoczny(pg, 'button[data-idz="przygotowanie"]').click()
    pg.wait_for_timeout(6000)


def wejdzDoProduktu(pg, dane, nowe):
    """Wchodzi hasłem, a gdy konta na tym wydaniu nie ma — zakłada je i wchodzi."""
    kolejnosc = (zarejestruj, zaloguj) if nowe else (zaloguj, zarejestruj, zaloguj)
    for krok in kolejnosc:
        if not naBramie(pg):
            return True
        try:
            krok(pg, dane)
        except Exception:
            return not naBramie(pg)
    return not naBramie(pg)


# Miara układu liczona w oknie: elementy poza polem widzenia bez afordancji
# przewijania, pary nakładających się prostokątów i przewijanie poziome strony.
# Szerokości mierzone: telefon w pionie i w poziomie, tablet, progi w2 i w3
# oraz szerokość stanowiska Właściciela. Wysokości dobrane pod proporcje
# urządzeń, bo miara obszaru roboczego liczy się względem wysokości ekranu.
SZEROKOSCI = [
    ("telefon-pion", 360, 800),
    ("telefon-poziom", 800, 360),
    ("tablet", 768, 1024),
    ("w2", 960, 900),
    ("w3", 1280, 900),
    ("stanowisko", 2560, 1400),
]

# Miara układu liczona w oknie: elementy poza polem widzenia bez afordancji
# przewijania, pary nakładających się prostokątów i przewijanie poziome strony.
SONDA = r"""
() => {
  const de = document.documentElement;
  const vw = de.clientWidth, vh = de.clientHeight;
  const widoczny = (e) => {
    const c = getComputedStyle(e);
    if (c.display === 'none' || c.visibility === 'hidden' || c.opacity === '0') return false;
    const r = e.getBoundingClientRect();
    return r.width > 0 && r.height > 0 && e.offsetParent !== null;
  };
  // Przewijalny przodek jest afordancją tylko wtedy, gdy pasek przewijania
  // jest widoczny: `scrollbar-width: none` chowa jedyny znak, po którym
  // Operator poznaje, że treść idzie dalej.
  const przewijalnyPrzodek = (e) => {
    for (let w = e.parentElement; w !== null; w = w.parentElement) {
      const c = getComputedStyle(w);
      const idzie = /(auto|scroll)/.test(c.overflowX + c.overflowY);
      if (!idzie) continue;
      if (c.scrollbarWidth === 'none') continue;
      return true;
    }
    return false;
  };
  const poza = [];
  const widoczne = [];
  for (const e of document.querySelectorAll('body *')) {
    if (!widoczny(e)) continue;
    const r = e.getBoundingClientRect();
    widoczne.push({ e, r });
    if (r.right > vw + 2 || r.left < -2) {
      if (!przewijalnyPrzodek(e)) {
        poza.push({ k: (typeof e.className === 'string' ? e.className : '').slice(0, 40),
                    l: Math.round(r.left), r: Math.round(r.right) });
      }
    }
  }
  // Nakładka liczy się między rodzeństwem: przodek zawsze przykrywa potomka,
  // a element ustawiony bezwzględnie leży na innych z zamiaru. Wnętrze rysunku
  // wektorowego zostaje poza miarą — kreski znaku nachodzą na siebie z natury.
  // Zadeklarowana kolejność nakładania jest takim samym zamiarem jak ustawienie
  // bezwzględne: nota wydawcy leży na pasie działań w pustej części kolumny
  // tożsamości, gdzie niczego nie zasłania, i zgłaszała się jako wada.
  const zZamiarem = (e) => {
    const c = getComputedStyle(e);
    return c.position !== 'static' || c.zIndex !== 'auto';
  };
  const wRysunku = (e) => e.closest('svg') !== null;
  const nakladki = [];
  for (let i = 0; i < widoczne.length && nakladki.length < 30; i++) {
    const a = widoczne[i];
    if (wRysunku(a.e)) continue;
    if (zZamiarem(a.e)) continue;
    for (let j = i + 1; j < widoczne.length; j++) {
      const b = widoczne[j];
      if (a.e.parentElement !== b.e.parentElement) continue;
      if (wRysunku(b.e)) continue;
      if (zZamiarem(b.e)) continue;
      const p = a.r, q = b.r;
      const nachodzi = !(p.right <= q.left + 1 || q.right <= p.left + 1 ||
                         p.bottom <= q.top + 1 || q.bottom <= p.top + 1);
      if (nachodzi) {
        nakladki.push({
          a: (typeof a.e.className === 'string' ? a.e.className : a.e.tagName).slice(0, 30),
          b: (typeof b.e.className === 'string' ? b.e.className : b.e.tagName).slice(0, 30),
        });
        break;
      }
    }
  }
  // Dokument niesie po jednym panelu na stan przepływu i widoczny jest jeden;
  // pierwszy z wykazu bywa ukryty i dawał miarę zera przy sprawnym oknie.
  const obszar = [...document.querySelectorAll(
    '.dn-obszar-panel--glowny, .sta-obszar, .we-panel')].find(widoczny) ?? null;
  return {
    vw, vh,
    przewijPoziomo: de.scrollWidth > vw + 2,
    poza: poza.slice(0, 20),
    liczbaPoza: poza.length,
    nakladki: nakladki.slice(0, 10),
    liczbaNakladek: nakladki.length,
    obszarRoboczyProcent: obszar === null ? null
      : Math.round(obszar.getBoundingClientRect().height / vh * 100),
    powloka: de.dataset.powloka ?? null,
    martweSterowanieOkna: [...document.querySelectorAll('.dn-belka-okno, .we-belka-sterowanie')]
      .filter(widoczny).length,
  };
}
"""


def main():
    rozbior = argparse.ArgumentParser(description=__doc__)
    rozbior.add_argument("--adres", default=os.environ.get("DANACO_ADRES_PROBY", ""),
                         help="adres wydania; bez niego szczebel schodzi jako pominięty")
    rozbior.add_argument("--uzytkownik", default=os.environ.get("DANACO_BRAMA_PROBY", ""),
                         help="poświadczenie bramy, postać login:hasło; bezpieczniej zmienną DANACO_BRAMA_PROBY "
                              "(argument widać w ps)")
    rozbior.add_argument("--zapis", default="", help="plik, do którego idzie pełny pomiar")
    opcje = rozbior.parse_args()

    if not opcje.adres:
        print("sprawdzian układu pominięty: bez --adres nie ma wydania, które można zmierzyć")
        return POMINIETY
    try:
        from playwright.sync_api import sync_playwright
    except ImportError:
        print("sprawdzian układu pominięty: nie ma biblioteki playwright w tym interpreterze")
        return POMINIETY

    cel = opcje.adres

    poswiadczenie = None
    if opcje.uzytkownik:
        login, _, haslo = opcje.uzytkownik.partition(":")
        poswiadczenie = {"username": login, "password": haslo}

    konto, kontoNowe = poswiadczenieSondy()
    wyniki, usterki = {}, []

    def zmierz(pg, nazwa, bledy, wyniki, usterki):
        miara = pg.evaluate(SONDA)
        miara["bledyStrony"] = list(bledy)
        wyniki[nazwa] = miara
        if miara["liczbaPoza"]:
            usterki.append(f"{nazwa}: {miara['liczbaPoza']} elementów poza polem widzenia "
                           f"bez afordancji przewijania")
        if miara["liczbaNakladek"]:
            usterki.append(f"{nazwa}: {miara['liczbaNakladek']} par nakładających się prostokątów")
        if miara["obszarRoboczyProcent"] is None:
            usterki.append(f"{nazwa}: w oknie nie ma widocznego obszaru roboczego, "
                           f"więc progu {OBSZAR_ROBOCZY_MIN}% nie ma z czego policzyć")
        elif miara["obszarRoboczyProcent"] < OBSZAR_ROBOCZY_MIN:
            usterki.append(f"{nazwa}: obszar roboczy zajmuje "
                           f"{miara['obszarRoboczyProcent']}% wysokości ekranu, "
                           f"próg wynosi {OBSZAR_ROBOCZY_MIN}%")
        if miara["przewijPoziomo"]:
            usterki.append(f"{nazwa}: strona przewija się poziomo")
        if miara["powloka"] == "przegladarka" and miara["martweSterowanieOkna"]:
            usterki.append(f"{nazwa}: sterowanie oknem systemowym stoi w przeglądarce, "
                           f"gdzie nie ma czym sterować")
        if bledy:
            usterki.append(f"{nazwa}: {len(bledy)} błędów strony")
    with sync_playwright() as p:
        br = p.chromium.launch(args=["--no-sandbox"] if os.geteuid() == 0 else [])
        for nazwa, szer, wys in SZEROKOSCI:
            ctx = br.new_context(viewport={"width": szer, "height": wys}, locale="pl-PL",
                                 http_credentials=poswiadczenie)
            pg = ctx.new_page()
            bledy = []
            pg.on("pageerror", lambda e: bledy.append(str(e)[:200]))
            pg.goto(cel, wait_until="domcontentloaded", timeout=60000)
            pg.wait_for_timeout(6000)
            zmierz(pg, f"{nazwa} brama", bledy, wyniki, usterki)

            if not wejdzDoProduktu(pg, konto, kontoNowe):
                usterki.append(f"{nazwa}: sonda nie weszła do produktu — okna po "
                               f"zalogowaniu zostały niezmierzone")
            else:
                kontoNowe = False
                zmierz(pg, f"{nazwa} produkt", bledy, wyniki, usterki)
            ctx.close()
        br.close()

    if opcje.zapis:
        pathlib.Path(opcje.zapis).write_text(json.dumps(wyniki, ensure_ascii=False, indent=1))

    for nazwa, m in wyniki.items():
        print(f"  {nazwa:<24} poza={m['liczbaPoza']:<4} nakładek={m['liczbaNakladek']:<3} "
              f"poziomo={'tak' if m['przewijPoziomo'] else 'nie':<3} "
              f"obszar={m['obszarRoboczyProcent']}%")
    if usterki:
        print("\nsprawdzian układu NIE przechodzi:")
        for u in usterki:
            print("  ✗", u)
        return 1
    print("\nsprawdzian układu przechodzi")
    return 0


if __name__ == "__main__":
    sys.exit(main())
