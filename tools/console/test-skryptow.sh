#!/usr/bin/env bash
# Sprawdziany regresji skryptów infrastruktury: hooka pre-push, skryptu maintainera postinst,
# narzędzia odprawa.mjs oraz zakazanych wzorców w drabinie i skrypcie wdrożenia. Każdy
# sprawdzian odtwarza usterkę, która wcześniej istniała; testy nie sięgają do sieci
# ani do prawdziwych katalogów systemu (postinst biegnie na kopii z podmienionymi ścieżkami).
#
# Użycie: bash tools/console/test-skryptow.sh   (kod 0 = wszystko zdane)
set -uo pipefail

# Uruchomiony z haka (pre-commit) dziedziczy zmienne wskazujące repozytorium wołającego;
# polecenia na repozytoriach próbnych musiałyby je zdjąć, inaczej trafiłyby w prawdziwy indeks.
unset GIT_DIR GIT_INDEX_FILE GIT_WORK_TREE GIT_PREFIX GIT_COMMON_DIR GIT_OBJECT_DIRECTORY GIT_ALTERNATE_OBJECT_DIRECTORIES

KORZEN="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
ROBOCZY="$(mktemp -d)"
trap 'rm -rf "$ROBOCZY"' EXIT
BLEDY=0

zdany() { printf '   zdany: %s\n' "$1"; }
oblany() { printf '   OBLANY: %s\n' "$1"; BLEDY=$((BLEDY + 1)); }
pominiety() { printf '   pominięty: %s\n' "$1"; }

# ── pre-push: ssh w środku pętli nie może zjadać kolejnych odnośników ──────────────
# Hak skanuje zakres przez ssh (gdy nie ma gitleaks), a ssh bez -n czyta standardowe wejście
# tej samej pętli `while read`: drugi odnośnik, w tym nadpisanie historii, znikał bez śladu.
sprawdz_pre_push() {
	local repo="$ROBOCZY/repo" stub="$ROBOCZY/stub-pp" c1 c2 wejscie kod
	mkdir -p "$repo" "$stub"
	# Stub ssh kończy się sukcesem i jak prawdziwy: bez -n czyta standardowe wejście, z -n nie dotyka go.
	# Ścieżka cat jest bezwzględna, bo hak biegnie z PATH ograniczonym do stubów; goły cat by nie
	# wystartował, stub nie zjadłby niczego, a test przechodziłby także na uszkodzonym haku.
	printf '#!/bin/sh\nif [ "$1" != "-n" ]; then %s >/dev/null; fi\nexit 0\n' "$(command -v cat)" >"$stub/ssh"
	chmod +x "$stub/ssh"
	ln -s "$(command -v git)" "$stub/git"
	(
		cd "$repo" || exit 1
		git init -q . &&
			git -c user.email=t@t -c user.name=t commit -q --allow-empty -m pierwszy &&
			git -c user.email=t@t -c user.name=t commit -q --allow-empty -m drugi
	) || {
		pominiety "pre-push: nie udało się przygotować repozytorium próbnego"
		return
	}
	c1="$(git -C "$repo" rev-parse HEAD~1)"
	c2="$(git -C "$repo" rev-parse HEAD)"
	# Odnośnik 1: nowa gałąź (idzie przez skan). Odnośnik 2: zdalny c2 nie jest przodkiem lokalnego c1.
	wejscie="refs/heads/a $c2 refs/heads/a 0000000000000000000000000000000000000000
refs/heads/b $c1 refs/heads/b $c2"
	(cd "$repo" && PATH="$stub" /bin/bash "$KORZEN/.githooks/pre-push" origin <<<"$wejscie" >/dev/null 2>&1)
	kod=$?
	if [ "$kod" -ne 0 ]; then
		zdany "pre-push odrzuca nadpisanie historii także jako drugi odnośnik po skanie przez ssh"
	else
		oblany "pre-push przepuścił nadpisanie historii w drugim odnośniku (ssh zjadł wejście pętli)"
	fi
}

# ── postinst: aktualizacja podnosi usługę, klucz powstaje atomowo i raz ───────────
sprawdz_postinst() {
	local t="$ROBOCZY/pi" stub="$ROBOCZY/stub-pi" skrypt dziennik klucz
	mkdir -p "$t/etc/danaco-console" "$t/var/lib/danaco-console" "$t/run/systemd/system" "$stub"
	dziennik="$t/systemctl.log"
	klucz="$t/etc/danaco-console/sejf.klucz"
	for polecenie in getent adduser addgroup chown; do
		printf '#!/bin/sh\nexit 0\n' >"$stub/$polecenie"
	done
	printf '#!/bin/sh\necho "$*" >>%s\nexit 0\n' "$dziennik" >"$stub/systemctl"
	chmod +x "$stub"/*
	for narzedzie in mkdir chmod od tr dirname rm mv cat echo; do
		ln -sf "$(command -v "$narzedzie")" "$stub/$narzedzie" 2>/dev/null || true
	done
	skrypt="$t/postinst"
	sed -e "s#/etc/danaco-console#$t/etc/danaco-console#g" \
		-e "s#/var/lib/danaco-console#$t/var/lib/danaco-console#g" \
		-e "s#/run/systemd/system#$t/run/systemd/system#g" \
		"$KORZEN/apps/console/packaging/drzewo/DEBIAN/postinst" >"$skrypt"

	# Instalacja świeża: usługa startuje, klucz ma 64 znaki szesnastkowe i prawa 0400.
	PATH="$stub" /bin/sh "$skrypt" configure >/dev/null 2>&1
	if [ "$(tr -d '\n' <"$klucz" 2>/dev/null | wc -c)" -eq 64 ] && [ ! -e "$klucz.czesciowy" ]; then
		zdany "postinst zakłada klucz szyfrowania magazynu poświadczeń (64 znaki) bez pliku częściowego"
	else
		oblany "postinst nie założył poprawnego klucza szyfrowania magazynu poświadczeń"
	fi
	local przed po
	przed="$(cat "$klucz" 2>/dev/null)"
	: >"$dziennik"
	# Aktualizacja (drugi argument = poprzednia wersja): jednostka zatrzymana przez prerm musi wstać.
	PATH="$stub" /bin/sh "$skrypt" configure 1.0.0 >/dev/null 2>&1
	po="$(cat "$klucz" 2>/dev/null)"
	if [ "$przed" = "$po" ]; then
		zdany "postinst nie zmienia istniejącego klucza szyfrowania magazynu poświadczeń"
	else
		oblany "postinst nadpisał istniejący klucz szyfrowania magazynu poświadczeń"
	fi
	if grep -qE '^restart danaco-console\.service' "$dziennik" && ! grep -q 'try-restart' "$dziennik"; then
		zdany "postinst przy aktualizacji restartuje usługę (nie try-restart, który pomija zatrzymaną)"
	else
		oblany "postinst przy aktualizacji nie podnosi zatrzymanej usługi: $(tr '\n' ';' <"$dziennik")"
	fi
}

# ── odprawa.mjs: ścieżka z korzenia repozytorium (jak w przykładach użycia) ────────
sprawdz_odprawe() {
	if ! command -v node >/dev/null 2>&1; then
		pominiety "odprawa.mjs: brak node"
		return
	fi
	if (cd "$KORZEN" && node apps/console/pomocniki/odprawa.mjs apps/console/klient/src >/dev/null 2>&1); then
		zdany "odprawa.mjs przyjmuje ścieżkę z korzenia repozytorium"
	else
		oblany "odprawa.mjs odrzuca ścieżkę z korzenia repozytorium (apps/console/klient/src)"
	fi
}

# ── guard tekstowy: wzorce, które wcześniej psuły skrypty ─────────────────────────
sprawdz_guard() {
	# Potok `| grep -q` przy `pipefail` zrywa nadawcę sygnałem, a trafienie wygląda na porażkę.
	if grep -nE "\| *grep -q" "$KORZEN/tools/console/drabina.sh" >/dev/null; then
		oblany "drabina.sh: potok z grep -q przy pipefail (trafienie BLOK mogłoby zniknąć)"
	else
		zdany "drabina.sh bez potoku z grep -q"
	fi
	# gofmt z wyciszonym stderr uznaje plik z błędem składni za sformatowany.
	if grep -nE "xargs -0 gofmt -l 2>/dev/null" "$KORZEN/tools/console/drabina.sh" >/dev/null; then
		oblany "drabina.sh: gofmt z wyciszonymi błędami"
	else
		zdany "drabina.sh nie wycisza błędów gofmt"
	fi
	# Przy set -e i pipefail nieudane pytanie curl w podstawieniu przerywa wdrożenie bez ponowienia.
	local goly
	goly="$(grep -nE '^[[:space:]]*[A-Z_]+="\$\(zapytaj' "$KORZEN/tools/console/deploy.sh" | grep -v '|| true)' || true)"
	if [ -z "$goly" ]; then
		zdany "deploy.sh: każde pytanie curl w podstawieniu ma ponowienie (|| true)"
	else
		oblany "deploy.sh: pytanie curl bez || true przerwie skrypt w pierwszej próbie: $goly"
	fi
}

printf '── pre-push\n'
sprawdz_pre_push
printf '── postinst\n'
sprawdz_postinst
printf '── odprawa\n'
sprawdz_odprawe
printf '── guard tekstowy\n'
sprawdz_guard

if [ "$BLEDY" -ne 0 ]; then
	printf '\nSPRAWDZIANY SKRYPTÓW OBLANE: %s\n' "$BLEDY" >&2
	exit 1
fi
printf '\nsprawdziany skryptów zdane\n'
