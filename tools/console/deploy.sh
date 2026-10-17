#!/usr/bin/env bash
# Wdrożenie wydania Danaco Console na maszynę danaco-server: budowa, suma
# kontrolna, kopia bazy, podmiana, restart jednostki i sprawdzenie, że pod
# adresem stoi dokładnie to, co zbudowano. Dotąd wdrożenie było ręcznym
# kopiowaniem — stąd wersja produkcyjna sprzed sześciu dni i pakiet zbudowany,
# lecz nigdy niewdrożony.

set -euo pipefail

KORZEN="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
BUDOWA="$KORZEN/apps/console"
DRZEWO_WDROZENIA=/danaco-server/danaco-projects/danaco-console/environments/production/app
PUNKT_PRZYWRACANIA=/danaco-server/danaco-projects/danaco-console/releases

WYDANIE="${1:-}"
case "$WYDANIE" in
aplikacja) JEDNOSTKA=danaco-console;         DANE=/danaco-server/danaco-projects/danaco-console/environments/production/data/console;         ADRES=https://console.danaco-group.pl ;;
studio)    JEDNOSTKA=danaco-console-studio;  DANE=/danaco-server/danaco-projects/danaco-console/environments/production/data/studio;  ADRES=https://console2.danaco-group.pl ;;
podglad)   JEDNOSTKA=danaco-console-podglad; DANE=/danaco-server/danaco-projects/danaco-console/environments/production/data/podglad; ADRES=https://console3.danaco-group.pl ;;
*)
	echo "użycie: deploy.sh {aplikacja|studio|podglad} [--bez-budowy] [--bez-rdzenia]" >&2
	exit 2
	;;
esac

# Wydanie podglądu stoi za bramą uwierzytelnienia podstawowego (Caddyfile),
# więc sprawdzenie pod adresem musi się nią przedstawić. Hasło leży poza
# repozytorium, w pliku czytelnym dla grupy wdrożeniowej.
PLIK_DOSTEPU=/etc/danaco/secrets/danaco-console/preview.access
POSWIADCZENIE=()
if [ "$WYDANIE" = podglad ] && [ -r "$PLIK_DOSTEPU" ]; then
	POSWIADCZENIE=(-u "operator:$(cat "$PLIK_DOSTEPU")")
fi

BEZ_BUDOWY=nie
BEZ_RDZENIA=nie
for arg in "${@:2}"; do
	case "$arg" in
	--bez-budowy) BEZ_BUDOWY=tak ;;
	--bez-rdzenia) BEZ_RDZENIA=tak ;;
	*) echo "nieznany argument: $arg" >&2; exit 2 ;;
	esac
done

CEL="$DRZEWO_WDROZENIA/$WYDANIE"
ZNACZNIK="$(date -u +%Y%m%dT%H%M%SZ)"

krok() { printf '\n══ %s\n' "$1"; }
padnij() { printf '✗ %s\n' "$1" >&2; exit 1; }

krok "stan wyjściowy"
printf '  wydanie:   %s (%s)\n' "$WYDANIE" "$JEDNOSTKA"
printf '  katalog:   %s\n' "$CEL"
printf '  rewizja:   %s\n' "$(git -C "$KORZEN" rev-parse --short HEAD)"
[ -z "$(git -C "$KORZEN" status --porcelain)" ] ||
	printf '  UWAGA: drzewo robocze niezatwierdzone — wdrażasz stan spoza historii\n'

if [ "$BEZ_BUDOWY" = nie ]; then
	krok "budowa"
	(cd "$BUDOWA" && go build -o /tmp/danaco-console-"$ZNACZNIK" ./server/cmd/danaco-console) ||
		padnij "rdzeń się nie zbudował"
	(cd "$BUDOWA/klient" && npx tsc --noEmit) || padnij "kontrola typów klienta nie przechodzi"
	(cd "$BUDOWA/klient" && npx vite build >/dev/null) || padnij "pakiet interfejsu się nie zbudował"
	printf '  rdzeń:  %s\n' "$(du -h /tmp/danaco-console-"$ZNACZNIK" | cut -f1)"
	printf '  pakiet: %s\n' "$(du -sh "$BUDOWA/klient/dist" | cut -f1)"
fi

[ -d "$BUDOWA/klient/dist" ] || padnij "brak pakietu interfejsu: $BUDOWA/klient/dist"
[ -f "$BUDOWA/klient/dist/manifest.json" ] || padnij "pakiet bez manifestu — telefon nie założy skrótu"

krok "sumy kontrolne pakietu"
ODCISK="$(cd "$BUDOWA/klient/dist" && find . -type f -print0 | sort -z | xargs -0 sha256sum | sha256sum | cut -c1-16)"
printf '  odcisk pakietu: %s\n' "$ODCISK"

krok "kopia bazy"
if [ -f "$DANE/danaco-console.db" ]; then
	mkdir -p "$PUNKT_PRZYWRACANIA"
	rm -f -- "$PUNKT_PRZYWRACANIA"/poprzednia-baza-"$WYDANIE"-*.db
	KOPIA="$PUNKT_PRZYWRACANIA/poprzednia-baza-$WYDANIE-$ZNACZNIK.db"
	# Kopia idzie drogą `.backup` biblioteki SQLite, nie kopiowaniem pliku:
	# baza pracuje w trybie WAL, więc sam plik bez dziennika bywa niespójny.
	sudo -n python3 -c "
import sqlite3, sys
zrodlo = sqlite3.connect(sys.argv[1])
cel = sqlite3.connect(sys.argv[2])
with cel:
    zrodlo.backup(cel)
cel.close(); zrodlo.close()
" "$DANE/danaco-console.db" "$KOPIA" ||
		padnij "kopia bazy się nie udała — wdrożenia bez niej nie prowadzimy"
	sudo -n python3 -c "
import sqlite3, sys
b = sqlite3.connect(sys.argv[1])
stan = b.execute('pragma integrity_check').fetchone()[0]
print('  spójność kopii:', stan)
sys.exit(0 if stan == 'ok' else 1)
" "$KOPIA" || padnij "kopia bazy nie przeszła sprawdzenia spójności"
	printf '  kopia: %s (%s)\n' "$KOPIA" "$(sudo -n du -h "$KOPIA" | cut -f1)"
else
	printf '  baza jeszcze nie istnieje — kopii nie ma czego robić\n'
fi

krok "podmiana"
sudo -n mkdir -p "$CEL/klient"
sudo -n rsync -a --delete "$BUDOWA/klient/dist/" "$CEL/klient/dist/"
if [ "$BEZ_RDZENIA" = nie ] && [ -f /tmp/danaco-console-"$ZNACZNIK" ]; then
	mkdir -p "$PUNKT_PRZYWRACANIA"
	rm -f -- "$PUNKT_PRZYWRACANIA"/poprzedni-rdzen-"$WYDANIE"-*
	[ -f "$CEL/danaco-console" ] &&
		sudo -n cp -a "$CEL/danaco-console" "$PUNKT_PRZYWRACANIA/poprzedni-rdzen-$WYDANIE-$ZNACZNIK"
	sudo -n install -m 0755 /tmp/danaco-console-"$ZNACZNIK" "$CEL/danaco-console"
	printf '  rdzeń podmieniony\n'
else
	printf '  rdzeń bez zmian (--bez-rdzenia)\n'
fi
# Strona pomiaru ekranu jedzie na wydania, na których prowadzi się odbiór
# z urządzenia fizycznego. Nic jej nie woła z produktu; stoi pod własnym adresem.
if [ "$WYDANIE" != studio ]; then
	sudo -n cp "$KORZEN/tools/console/screen-measurement.html" "$CEL/klient/dist/pomiar.html"
fi
sudo -n chown -R danaco-official:danaco-projekty "$CEL/klient"

krok "restart jednostki"
sudo -n systemctl restart "$JEDNOSTKA"
sleep 3
sudo -n systemctl is-active --quiet "$JEDNOSTKA" || padnij "jednostka nie wstała: $JEDNOSTKA"
LICZBA_STARTOW="$(sudo -n systemctl show "$JEDNOSTKA" -p NRestarts --value)"
printf '  jednostka czynna, restartów od uruchomienia: %s\n' "$LICZBA_STARTOW"

krok "sprawdzenie pod adresem"
# Rdzeń wstaje kilka sekund; pierwsze pytanie po restarcie trafia w bramę bez
# odbiorcy i wraca puste. Pytanie idzie więc kilka razy, zanim uznamy odpowiedź.
WYDANY=""
for _ in 1 2 3 4 5 6 7 8; do
	WYDANY="$(curl -sI "${POSWIADCZENIE[@]}" "$ADRES/" --max-time 20 | tr -d '\r' | awk -F': ' '/^[Ll]ast-[Mm]odified/{print $2}')"
	[ -n "$WYDANY" ] && break
	sleep 3
done
LOKALNY="$(date -u -r "$CEL/klient/dist/index.html" '+%a, %d %b %Y %H:%M:%S GMT')"
printf '  last-modified pod adresem: %s\n' "$WYDANY"
printf '  last-modified w katalogu:  %s\n' "$LOKALNY"
[ "$WYDANY" = "$LOKALNY" ] || padnij "pod adresem stoi inny pakiet niż wdrożony"

TYP="$(curl -s -o /dev/null -w '%{content_type}' "${POSWIADCZENIE[@]}" "$ADRES/manifest.json" --max-time 20)"
printf '  typ manifestu: %s\n' "$TYP"
case "$TYP" in
application/json*|application/manifest+json*) ;;
*) padnij "manifest oddany jako $TYP — telefon go odrzuci" ;;
esac

# Adres bez pliku na pierwszym poziomie dostaje dokument wejściowy; adres
# głębszy wraca do korzenia, bo względne adresy paczek rozwiązałyby się tam
# w nieistniejące miejsce.
KOD_PLYTKI="$(curl -s -o /dev/null -w '%{http_code}' "${POSWIADCZENIE[@]}" "$ADRES/centrum" --max-time 20)"
[ "$KOD_PLYTKI" = 200 ] || padnij "trasa awaryjna jednej strony nie oddaje dokumentu wejściowego"
KOD_GLEBOKI="$(curl -s -o /dev/null -w '%{http_code}' "${POSWIADCZENIE[@]}" "$ADRES/centrum/sesja/1" --max-time 20)"
[ "$KOD_GLEBOKI" = 302 ] || padnij "adres głębszy nie wraca do korzenia (kod $KOD_GLEBOKI)"

rm -f /tmp/danaco-console-"$ZNACZNIK"
printf '\n✓ wdrożone: %s · rewizja %s · odcisk %s\n' "$WYDANIE" "$(git -C "$KORZEN" rev-parse --short HEAD)" "$ODCISK"
