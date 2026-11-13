#!/usr/bin/env bash
# =============================================================================
# uruchom-stdio.sh — uruchomienie serwera MCP „mcp-danaco-pulpit-console" (stdio).
#
# Wywoływany przez aplikacje pulpitowe (Danaco Console, Danaco Pilot) przez SSH.
# Tryb uprawnień przekazuje klient — argumentem albo zmienną DANACO_MCP_SERVER_MODE:
#
#   uruchom-stdio.sh            → tryb odczytu (domyślny, bezpieczny)
#   uruchom-stdio.sh zapis      → tryb zapisu (pliki, powłoka, restart usług)
#
# Danaco Core CRS / © Danaco Holding Group
# =============================================================================
set -euo pipefail

# Po migracji katalogów (07.10.2026): katalog skryptu zamiast dawnego /opt/danaco/most-konsoli.
KATALOG="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

# Argument pierwszeństwa nad zmienną środowiskową; brak obu = odczyt.
if [[ $# -ge 1 && -n "${1:-}" ]]; then
  export DANACO_MCP_SERVER_MODE="$1"
else
  export DANACO_MCP_SERVER_MODE="${DANACO_MCP_SERVER_MODE:-odczyt}"
fi

PYTHON="$(command -v python3)"
[[ -x "$PYTHON" ]] || { echo "BŁĄD: brak python3" >&2; exit 1; }

cd "$KATALOG"
exec "$PYTHON" desktop_mcp_server.py
