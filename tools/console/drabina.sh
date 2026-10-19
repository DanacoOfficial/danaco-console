#!/usr/bin/env bash
# Drabina weryfikacji budowy Danaco Console. Uruchamiana przed zapisem rewizji
# i przed odbiorem terenu; do tej pory istniała wyłącznie jako proza w dokumencie,
# więc nikt jej nie przechodził i nikt tego nie zauważał.
#
# Użycie: bash tools/console/drabina.sh [szybka|pelna]
#   szybka — format, budowa, dyscyplina; sekundy, nadaje się pod hook
#   pelna  — szybka wraz ze sprawdzianami rdzenia i klienta; minuty
set -uo pipefail

KORZEN="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
TRYB="${1:-szybka}"
NIEPOWODZEN=0

szczebel() { printf '\n── %s\n' "$1"; }
zdany() { printf '   zdany: %s\n' "$1"; }
oblany() { printf '   OBLANY: %s\n' "$1"; NIEPOWODZEN=$((NIEPOWODZEN + 1)); }
pominiety() { printf '   pominięty: %s\n' "$1"; }

# Adres wydania próbnego dla szczebli mierzących zachowanie okna. Domyślnie
# wydanie podglądu na pętli zwrotnej, bo pod adresem publicznym stoi brama.
ADRES_PROBY="${DANACO_TEST_ADDRESS:-http://127.0.0.1:17872/}"

# Interpreter z biblioteką playwright dla szczebli mierzonych przeglądarką. Po migracji katalogów
# (07.10.2026) nie ma już /home/ubuntu/pw-venv; bez playwright sprawdziany zwracają 2 (pominięty).
PYTHON_PROBY="${DANACO_TEST_PYTHON:-python3}"
# Wagi modeli dla sprawdzianów rdzenia: dawne /opt/danaco-modele leży w /danaco-server/danaco-cache.
MODELE_PROBY="${DANACO_MODELS_DIR:-/danaco-server/danaco-cache/models/danaco-modele}"

# Szczebel mierzony przeglądarką: kod 2 znaczy „nie było czym zmierzyć" i nie
# liczy się ani jako zdany, ani jako oblany.
szczebel_pomiaru() {
	local opis="$1"
	shift
	local wynik=0
	# Brak skryptu to usterka drabiny, nie „nie było czym zmierzyć": kod 2 interpretera
	# dla nieistniejącego pliku nie może wyglądać jak pominięcie.
	if [ ! -f "$2" ]; then
		oblany "$opis — brak skryptu: $2"
		return
	fi
	"$@" 2>&1 | tail -12 || wynik=$?
	case "$wynik" in
	0) zdany "$opis" ;;
	2) pominiety "$opis" ;;
	*) oblany "$opis" ;;
	esac
}

cd "$KORZEN"

szczebel "Istnienie ścieżek w skryptach i dokumentach"
if bash tools/console/sprawdz-sciezki.sh; then
	zdany "żadnego odwołania do katalogów sprzed monorepo"
else
	oblany "odwołania do katalogów sprzed monorepo (patrz wynik powyżej)"
fi

szczebel "Sprawdziany skryptów infrastruktury"
if WYNIK_SKRYPTOW="$(bash tools/console/test-skryptow.sh 2>&1)"; then
	zdany "hak pre-push, postinst, odprawa i guard wzorców"
else
	printf '%s\n' "$WYNIK_SKRYPTOW" | tail -12
	oblany "sprawdziany skryptów infrastruktury (patrz wynik powyżej)"
fi

szczebel "Format plików Go"
# Błędy gofmt (plik, którego nie da się rozebrać) idą do tego samego wyniku: wyciszone
# zostawiłyby plik z błędem składni jako „sformatowany".
NIESFORMATOWANE="$(find apps/console tools/console -name '*.go' -not -path '*/node_modules/*' -print0 2>/dev/null |
	xargs -0 gofmt -l 2>&1)"
if [ -z "$NIESFORMATOWANE" ]; then
	zdany "gofmt nie zgłasza żadnego pliku"
else
	oblany "gofmt zgłasza pliki: $(echo "$NIESFORMATOWANE" | tr '\n' ' ')"
fi

szczebel "Budowa rdzenia"
if (cd apps/console/server && go build ./... 2>&1); then
	zdany "go build ./... przechodzi"
else
	oblany "go build ./... nie przechodzi"
fi

szczebel "Analiza statyczna rdzenia"
if (cd apps/console/server && go vet ./... 2>&1 | head -20); then
	zdany "go vet bez zastrzeżeń"
else
	oblany "go vet zgłasza zastrzeżenia"
fi

szczebel "Dyscyplina inżynierska"
# Na maszynie stoi kilka wydań walidatora o różnych progach udziału komentarzy.
# Pierwsze trafienie wyszukiwania dawało próg losowy w rozrzucie czterokrotnym,
# więc wydanie dobiera się po zgodności z progiem zapisanym w standardzie redakcji.
PROG_STANDARDU=0.05
WALIDATOR=""
while IFS= read -r kandydat; do
	[ -z "$kandydat" ] && continue
	NASTAWA="$(dirname "$kandydat")/dyscyplina.config.json"
	[ -r "$NASTAWA" ] || continue
	if grep -q "\"max_udzial_komentarzy\"[[:space:]]*:[[:space:]]*$PROG_STANDARDU" "$NASTAWA"; then
		WALIDATOR="$kandydat"
		break
	fi
done < <(find "$HOME/.claude" -name style_guard.py 2>/dev/null | sort)
if [ -z "$WALIDATOR" ]; then
	printf '   pominięty: walidatora dyscypliny nie ma na tej maszynie\n'
else
	ZMIENIONE="$(git diff --cached --name-only --diff-filter=ACM 2>/dev/null |
		grep -E '\.(go|ts|js|css|py|sh)$' || true)"
	[ -z "$ZMIENIONE" ] && ZMIENIONE="$(git diff --name-only --diff-filter=ACM 2>/dev/null |
		grep -E '\.(go|ts|js|css|py|sh)$' || true)"
	if [ -z "$ZMIENIONE" ]; then
		printf '   pominięty: brak zmienionych plików kodu\n'
	else
		# Wynik walidatora idzie najpierw do zmiennej: w potoku z `grep -q` przy `pipefail`
		# wczesne wyjście grepa zrywa walidator sygnałem, potok kończy się kodem niezerowym
		# i trafienie BLOK wyglądałoby na brak naruszeń.
		WYNIK_WALIDATORA="$(echo "$ZMIENIONE" | xargs python3 "$WALIDATOR" 2>&1 || true)"
		if grep -q 'BLOK' <<<"$WYNIK_WALIDATORA"; then
			oblany "walidator dyscypliny zgłasza naruszenia blokujące w plikach zmienionych"
		else
			zdany "walidator dyscypliny bez naruszeń blokujących"
		fi
	fi
fi

szczebel "Świeżość wytworów kontraktu"
if [ -d apps/console/shared/gen ]; then
	# Komplet wytworow generatora. Rejestr komend klienta powstaje poza shared/,
	# wiec pominiecie go zostawialoby rozjazd kontraktu z wiazaniem bez kontroli.
	WYTWORY="apps/console/shared/contract.go apps/console/shared/contract.ts apps/console/klient/src/wiazanie/rejestr-komend.ts"
	# Odcisk: stan z git status wraz z treścią wytworów — sama liczba wierszy nie
	# widzi dalszej zmiany pliku już zmodyfikowanego.
	odcisk_wytworow() { { git status --porcelain $WYTWORY; cat $WYTWORY; } 2>/dev/null | sha256sum; }
	PRZED="$(odcisk_wytworow)"
	if (cd apps/console/klient && npm run kontrakt >/dev/null 2>&1); then
		PO="$(odcisk_wytworow)"
		if [ "$PRZED" = "$PO" ]; then
			zdany "wytwory kontraktu są świeże wobec contract.json"
		else
			oblany "wytwory kontraktu rozjechały się z contract.json — przebuduj i zapisz"
		fi
	else
		printf '   pominięty: generatora nie dało się uruchomić\n'
	fi
fi

szczebel "Pokrycie kontraktu przez interfejs"
[ -f tools/console/pokrycie-kontraktu.py ] || oblany "brak skryptu tools/console/pokrycie-kontraktu.py"
POKRYCIE="$(python3 tools/console/pokrycie-kontraktu.py .)"
if [ -n "$POKRYCIE" ]; then
	printf '   interfejs zna %s komend kontraktu\n' "$POKRYCIE"
else
	printf '   pominięty: pomiaru nie dało się wykonać\n'
fi

# Miara powyżej zalicza całą rodzinę komend po jednym wywołaniu katalogu
# modułu, więc pokazuje komplet niezależnie od stanu okien. Poniższa liczy
# wyłącznie komendy faktycznie wołane przez wiązania.
szczebel "Pokrycie kontraktu przez wiązania"
[ -f tools/console/pokrycie-wiazan.py ] || oblany "brak skryptu tools/console/pokrycie-wiazan.py"
WIAZANIA="$(python3 tools/console/pokrycie-wiazan.py .)"
if [ -n "$WIAZANIA" ]; then
	printf '   wiązania wołają %s komend kontraktu\n' "$WIAZANIA"
else
	printf '   pominięty: pomiaru nie dało się wykonać\n'
fi

if [ "$TRYB" = "pelna" ]; then
	szczebel "Sprawdziany klienta"
	if grep -q '"testy"' apps/console/klient/package.json; then
		if (cd apps/console/klient && npm run testy 2>&1 | tail -3); then
			zdany "sprawdziany klienta przechodzą"
		else
			oblany "sprawdziany klienta nie przechodzą"
		fi
	else
		printf '   pominięty: klient nie niesie sprawdzianów\n'
	fi

	szczebel "Układ okna i cykl życia"
	# Miara kodu nie dosięga układu: wszystkie pięć wad zgłoszonych przez
	# Właściciela stało w produkcie, gdy szczeble powyżej przechodziły czysto.
	szczebel_pomiaru "układ okna bez elementów poza polem widzenia i bez nakładek" \
		"$PYTHON_PROBY" tools/console/sprawdzian-ukladu.py --adres "$ADRES_PROBY"

	szczebel "Trwałość sesji po przeładowaniu"
	# Sprawdzian sesji wchodzi kontem, więc bez DANACO_TEST_ACCOUNT (login:hasło) nie ma czego
	# mierzyć; pominięcie ma być widoczne z powodem, nie ukryte w ogonie wyniku.
	if [ -z "${DANACO_TEST_ACCOUNT:-}" ]; then
		pominiety "sesja przeżywa przeładowanie karty — ustaw DANACO_TEST_ACCOUNT=login:hasło (bramę podaje DANACO_TEST_GATE)"
	else
		szczebel_pomiaru "sesja przeżywa przeładowanie karty" \
			"$PYTHON_PROBY" tools/console/sprawdzian-sesji.py --adres "$ADRES_PROBY"
	fi

	szczebel "Sprawdziany rdzenia — pełny bieg pod zamkiem"
	if DANACO_MODELS_DIR="$MODELE_PROBY" flock /tmp/danaco-bieg-pelny.lock \
		go test -C apps/console/server -count=1 -timeout 40m ./... 2>&1 | tail -5; then
		zdany "sprawdziany rdzenia przechodzą"
	else
		oblany "sprawdziany rdzenia nie przechodzą"
	fi
fi

printf '\n'
if [ "$NIEPOWODZEN" -eq 0 ]; then
	printf 'DRABINA ZDANA (%s)\n' "$TRYB"
	exit 0
fi
printf 'DRABINA OBLANA: %s szczebli\n' "$NIEPOWODZEN"
exit 1
