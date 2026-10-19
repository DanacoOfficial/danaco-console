#!/usr/bin/env bash
# Sprawdzian dryfu ścieżek po migracji katalogów na monorepo (commit 545ce69):
# budowa/ -> apps/console/, narzedzia/ -> tools/console/, prowadzenie/ -> docs/management/,
# design/ -> apps/console/design/. Skrypty, CI i instrukcje wykonania nie mogą
# już wołać starych przedrostków. Zakres: pliki śledzone, bez docs/ (dokumentacja
# ma własne, jeszcze nieuzgodnione odwołania historyczne) i bez .gitleaksignore
# (odciski starych commitów noszą dawne ścieżki z założenia).
#
# Użycie: bash tools/console/sprawdz-sciezki.sh   (kod 0 = czysto, 1 = są odwołania)
set -uo pipefail

KORZEN="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$KORZEN" || exit 2

# Przedrostek jako samodzielny człon ścieżki: przed nim nie może stać znak nazwy
# ani ukośnik (server/internal/narzedzia/ to pakiet Go, nie dawny katalog).
WZOR='(^|[^A-Za-z0-9_./-])(budowa|narzedzia|prowadzenie)/'

BLEDY=0
while IFS= read -r plik; do
	case "$plik" in
	docs/* | .gitleaksignore | tools/console/sprawdz-sciezki.sh) continue ;;
	apps/console/design/* | apps/console/witryna/* | apps/console/klient/* | apps/console/server/* | apps/console/shared/* | apps/console/desktop/* | apps/console/instalator/*) continue ;;
	esac
	[ -f "$plik" ] || continue
	TRAFIENIA="$(grep -nIE "$WZOR" -- "$plik" 2>/dev/null || true)"
	if [ -n "$TRAFIENIA" ]; then
		printf '%s\n' "$TRAFIENIA" | sed "s|^|$plik:|"
		BLEDY=$((BLEDY + 1))
	fi
done < <(git ls-files)

if [ "$BLEDY" -ne 0 ]; then
	printf '\n✗ %s plik(i) z odwołaniami do katalogów sprzed monorepo\n' "$BLEDY" >&2
	exit 1
fi
printf 'ścieżki: czysto\n'
