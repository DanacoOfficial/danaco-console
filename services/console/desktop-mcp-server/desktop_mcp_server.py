#!/usr/bin/env python3
# =============================================================================
# desktop_mcp_server.py — serwer MCP „mcp-danaco-pulpit-console"
#
# Wspólny serwer MCP dla aplikacji pulpitowych Danaco Console i Danaco Pilot.
# Transport: stdio (klient uruchamia proces przez SSH i rozmawia stdin/stdout).
#
# Zakres uprawnień ustala KLIENT przy uruchomieniu, zmienną DANACO_MCP_SERVER_MODE:
#   odczyt (domyślnie) — wyłącznie narzędzia nieinwazyjne
#   zapis              — dodatkowo zapis plików, polecenia powłoki, restart usług
# Narzędzia zapisu nie są wtedy nawet ogłaszane w tools/list, więc model ich nie widzi.
#
# Bez zależności zewnętrznych — działa na gołym Pythonie 3.9+, nie wymaga
# instalacji pakietów ani środowiska wirtualnego na serwerze produkcyjnym.
#
# Danaco Core CRS / © Danaco Holding Group
# =============================================================================
from __future__ import annotations

import json
import os
import platform
import re
import shutil
import socket
import subprocess
import sys
from pathlib import Path

WERSJA = "1.0.0"
NAZWA = "mcp-danaco-pulpit-console"
TRYB = os.environ.get("DANACO_MCP_SERVER_MODE", "odczyt").strip().lower()
ZAPIS = TRYB == "zapis"

# Katalogi, poza które serwer MCP nie wychodzi. Pusta lista = cały system plików.
KORZENIE = [k for k in os.environ.get("DANACO_MCP_SERVER_ROOTS", "").split(":") if k]
LIMIT_BAJTOW = int(os.environ.get("DANACO_MCP_SERVER_LIMIT", "200000"))


def _dozwolona(sciezka: str) -> Path:
    """Sprawdza, czy ścieżka mieści się w dozwolonych korzeniach. Zwraca ścieżkę bezwzględną."""
    p = Path(sciezka).expanduser().resolve()
    if not KORZENIE:
        return p
    for k in KORZENIE:
        try:
            p.relative_to(Path(k).resolve())
            return p
        except ValueError:
            continue
    raise PermissionError(f"Ścieżka poza dozwolonym obszarem: {p}")


def _formatuj(wynik) -> str:
    czesci = []
    if wynik.stdout:
        czesci.append(wynik.stdout.rstrip())
    if wynik.stderr:
        czesci.append("[stderr] " + wynik.stderr.rstrip())
    czesci.append(f"[kod wyjścia: {wynik.returncode}]")
    return "\n".join(czesci)


def _uruchom(argv: list, limit_s: int = 60) -> str:
    """Uruchamia program bez powłoki: argumenty nigdy nie są interpretowane jako polecenia."""
    wynik = subprocess.run(
        argv, shell=False, capture_output=True, text=True, errors="replace", timeout=limit_s
    )
    return _formatuj(wynik)


def _powloka(polecenie: str, limit_s: int = 60) -> str:
    """Polecenie powłoki — WYŁĄCZNIE dla narzędzia „wykonaj" (tryb zapisu, z założenia
    wykonuje dowolne polecenie). Narzędzia odczytu używają _uruchom (lista argumentów)."""
    wynik = subprocess.run(
        ["/bin/sh", "-c", polecenie], shell=False, capture_output=True, text=True,
        errors="replace", timeout=limit_s,
    )
    return _formatuj(wynik)


_NAZWA_USLUGI = re.compile(r"^[A-Za-z0-9_][A-Za-z0-9_.@:-]{0,127}$")


def _usluga(nazwa: str) -> str:
    """Waliduje nazwę jednostki systemd (bez spacji, metaznaków i wiodącego „-")."""
    if not isinstance(nazwa, str) or not _NAZWA_USLUGI.match(nazwa):
        raise ValueError(f"Niedozwolona nazwa usługi: {nazwa!r}")
    return nazwa


def _liczba(wartosc, minimum: int, maksimum: int) -> int:
    return max(minimum, min(maksimum, int(wartosc)))


# ── Narzędzia odczytu ────────────────────────────────────────────────────────

def n_stan_systemu() -> str:
    uzycie = shutil.disk_usage("/")
    obciazenie = os.getloadavg() if hasattr(os, "getloadavg") else (0, 0, 0)
    return json.dumps(
        {
            "host": socket.gethostname(),
            "system": platform.platform(),
            "python": platform.python_version(),
            "dysk_gb": {
                "całość": round(uzycie.total / 2**30, 1),
                "zajęte": round(uzycie.used / 2**30, 1),
                "wolne": round(uzycie.free / 2**30, 1),
            },
            "obciążenie": [round(x, 2) for x in obciazenie],
            "tryb_serwera_mcp": TRYB,
        },
        ensure_ascii=False,
        indent=2,
    )


def n_lista_plikow(sciezka: str = ".") -> str:
    p = _dozwolona(sciezka)
    if not p.is_dir():
        return f"Nie jest katalogiem: {p}"
    wpisy = []
    for x in sorted(p.iterdir(), key=lambda e: (not e.is_dir(), e.name.lower())):
        try:
            rozmiar = x.stat().st_size
        except OSError:
            rozmiar = -1
        wpisy.append(f"{'d' if x.is_dir() else '-'} {rozmiar:>12}  {x.name}")
    return f"{p}\n" + "\n".join(wpisy) if wpisy else f"{p}\n(pusty)"


def n_czytaj_plik(sciezka: str, od_linii: int = 1, ile_linii: int = 500) -> str:
    p = _dozwolona(sciezka)
    if not p.is_file():
        return f"Nie jest plikiem: {p}"
    if p.stat().st_size > LIMIT_BAJTOW * 10:
        return f"Plik za duży ({p.stat().st_size} B). Użyj ogon_logu albo zawęź zakres linii."
    linie = p.read_text(encoding="utf-8", errors="replace").splitlines()
    wycinek = linie[max(0, od_linii - 1) : max(0, od_linii - 1) + ile_linii]
    return "\n".join(f"{i:>6}\t{t}" for i, t in enumerate(wycinek, start=od_linii))


def n_ogon_logu(sciezka: str, ile_linii: int = 100) -> str:
    p = _dozwolona(sciezka)
    return _uruchom(["tail", "-n", str(_liczba(ile_linii, 1, 10000)), "--", str(p)])


def n_szukaj(wzorzec: str, katalog: str = ".", maks: int = 100) -> str:
    if not isinstance(wzorzec, str) or not wzorzec:
        raise ValueError("Pusty wzorzec")
    p = _dozwolona(katalog)
    # „-e" wiąże wzorzec jako wzorzec (nie opcję), „--" kończy opcje przed ścieżką.
    wynik = _uruchom(["grep", "-rn", "--binary-files=without-match", "-e", wzorzec, "--", str(p)])
    linie = wynik.split("\n")
    stopka = linie[-1]
    return "\n".join(linie[:-1][: _liczba(maks, 1, 10000)] + [stopka])


def n_stan_uslugi(usluga: str = "") -> str:
    if usluga:
        return _uruchom(["systemctl", "status", "--no-pager", "--lines=15", "--", _usluga(usluga)])
    wynik = _uruchom(["systemctl", "list-units", "--type=service", "--state=running", "--no-pager", "--no-legend"])
    linie = wynik.split("\n")
    return "\n".join(linie[:60] + ([linie[-1]] if len(linie) > 60 else []))


def n_dziennik_uslugi(usluga: str, ile_linii: int = 80) -> str:
    return _uruchom(["journalctl", "-u", _usluga(usluga), "-n", str(_liczba(ile_linii, 1, 10000)), "--no-pager"])


# ── Narzędzia zapisu (tylko w trybie „zapis") ────────────────────────────────

def n_zapisz_plik(sciezka: str, tresc: str) -> str:
    p = _dozwolona(sciezka)
    p.parent.mkdir(parents=True, exist_ok=True)
    if p.exists():
        kopia = p.with_suffix(p.suffix + ".bak")
        shutil.copy2(p, kopia)
        info = f" (kopia zapasowa: {kopia})"
    else:
        info = ""
    p.write_text(tresc, encoding="utf-8")
    return f"Zapisano {len(tresc)} znaków do {p}{info}"


def n_wykonaj(polecenie: str, limit_s: int = 60) -> str:
    return _powloka(polecenie, limit_s)


def n_restart_uslugi(usluga: str) -> str:
    u = _usluga(usluga)
    wynik = _uruchom(["sudo", "systemctl", "restart", "--", u])
    return wynik + "\n" + _uruchom(["systemctl", "is-active", "--", u])


# ── Rejestr narzędzi ─────────────────────────────────────────────────────────

def _t(nazwa, opis, wlasciwosci, wymagane, funkcja):
    return {
        "definicja": {
            "name": nazwa,
            "description": opis,
            "inputSchema": {"type": "object", "properties": wlasciwosci, "required": wymagane},
        },
        "funkcja": funkcja,
    }


S = {"type": "string"}
I = {"type": "integer"}

NARZEDZIA = [
    _t("stan_systemu", "Nazwa hosta, system, zajętość dysku i obciążenie serwera.", {}, [], n_stan_systemu),
    _t("lista_plikow", "Zawartość katalogu na serwerze.", {"sciezka": S}, [], n_lista_plikow),
    _t("czytaj_plik", "Treść pliku tekstowego z numeracją linii.", {"sciezka": S, "od_linii": I, "ile_linii": I}, ["sciezka"], n_czytaj_plik),
    _t("ogon_logu", "Ostatnie linie pliku (tail).", {"sciezka": S, "ile_linii": I}, ["sciezka"], n_ogon_logu),
    _t("szukaj", "Wyszukiwanie wzorca w plikach (grep -rn).", {"wzorzec": S, "katalog": S, "maks": I}, ["wzorzec"], n_szukaj),
    _t("stan_uslugi", "Stan wskazanej usługi systemd albo lista działających usług.", {"usluga": S}, [], n_stan_uslugi),
    _t("dziennik_uslugi", "Dziennik usługi (journalctl).", {"usluga": S, "ile_linii": I}, ["usluga"], n_dziennik_uslugi),
]

NARZEDZIA_ZAPISU = [
    _t("zapisz_plik", "Zapis pliku na serwerze; istniejący plik jest wcześniej kopiowany do .bak.", {"sciezka": S, "tresc": S}, ["sciezka", "tresc"], n_zapisz_plik),
    _t("wykonaj", "Wykonanie polecenia powłoki na serwerze.", {"polecenie": S, "limit_s": I}, ["polecenie"], n_wykonaj),
    _t("restart_uslugi", "Restart usługi systemd.", {"usluga": S}, ["usluga"], n_restart_uslugi),
]

if ZAPIS:
    NARZEDZIA = NARZEDZIA + NARZEDZIA_ZAPISU

WEDLUG_NAZWY = {n["definicja"]["name"]: n for n in NARZEDZIA}


# ── Pętla protokołu MCP (JSON-RPC 2.0 po stdio) ──────────────────────────────

def _odpowiedz(ident, wynik=None, blad=None):
    kom = {"jsonrpc": "2.0", "id": ident}
    if blad is not None:
        kom["error"] = blad
    else:
        kom["result"] = wynik
    sys.stdout.write(json.dumps(kom, ensure_ascii=False) + "\n")
    sys.stdout.flush()


def _obsluz(kom):
    metoda = kom.get("method")
    ident = kom.get("id")
    param = kom.get("params") or {}

    if metoda == "initialize":
        _odpowiedz(ident, {
            "protocolVersion": param.get("protocolVersion", "2024-11-05"),
            "capabilities": {"tools": {}},
            "serverInfo": {"name": NAZWA, "version": WERSJA},
            "instructions": (
                f"Most {NAZWA} na hoście {socket.gethostname()}. Tryb: {TRYB}. "
                f"{'Dostępne są narzędzia zapisu.' if ZAPIS else 'Wyłącznie narzędzia odczytu.'}"
            ),
        })
        return

    if metoda in ("notifications/initialized", "initialized"):
        return  # powiadomienie — brak odpowiedzi

    if metoda == "tools/list":
        _odpowiedz(ident, {"tools": [n["definicja"] for n in NARZEDZIA]})
        return

    if metoda == "tools/call":
        nazwa = param.get("name")
        argumenty = param.get("arguments") or {}
        wpis = WEDLUG_NAZWY.get(nazwa)
        if wpis is None:
            powod = "narzędzie zapisu niedostępne w trybie odczytu" if any(
                n["definicja"]["name"] == nazwa for n in NARZEDZIA_ZAPISU
            ) else "nieznane narzędzie"
            _odpowiedz(ident, {"content": [{"type": "text", "text": f"Odmowa: {powod} ({nazwa})."}], "isError": True})
            return
        try:
            tekst = wpis["funkcja"](**argumenty)
            if len(tekst) > LIMIT_BAJTOW:
                tekst = tekst[:LIMIT_BAJTOW] + f"\n… (skrócono do {LIMIT_BAJTOW} znaków)"
            _odpowiedz(ident, {"content": [{"type": "text", "text": tekst}], "isError": False})
        except Exception as e:  # błąd narzędzia wraca do modelu, nie wywraca serwera MCP
            _odpowiedz(ident, {"content": [{"type": "text", "text": f"Błąd narzędzia {nazwa}: {e}"}], "isError": True})
        return

    if metoda == "ping":
        _odpowiedz(ident, {})
        return

    if ident is not None:
        _odpowiedz(ident, blad={"code": -32601, "message": f"Nieznana metoda: {metoda}"})


def main():
    for linia in sys.stdin:
        linia = linia.strip()
        if not linia:
            continue
        try:
            kom = json.loads(linia)
        except json.JSONDecodeError:
            continue
        try:
            _obsluz(kom)
        except Exception as e:
            print(f"[most] błąd obsługi: {e}", file=sys.stderr, flush=True)


if __name__ == "__main__":
    main()
