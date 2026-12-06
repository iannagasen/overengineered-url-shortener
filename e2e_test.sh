#!/usr/bin/env bash
set -euo pipefail

# Colors (disabled when output is not a terminal or NO_COLOR is set)
if [[ -t 1 && -z "${NO_COLOR:-}" ]]; then
  GREEN=$'\033[0;32m'; RED=$'\033[0;31m'; YELLOW=$'\033[0;33m'; BOLD=$'\033[1m'; RESET=$'\033[0m'
else
  GREEN=""; RED=""; YELLOW=""; BOLD=""; RESET=""
fi

# Runs a check command; prints PASS/FAIL on one line, and the command + its output on failure
check() {
  local desc="$1"; shift
  printf '%s %-76s ' "${YELLOW}==>${RESET}" "$desc"
  local output
  if output=$("$@" 2>&1); then
    echo "${GREEN}✔ PASS${RESET}"
  else
    echo "${RED}✘ FAIL${RESET}"
    echo "    ${BOLD}command:${RESET} $*" >&2
    while IFS= read -r line; do echo "    ${RED}${line}${RESET}" >&2; done <<<"$output"
    exit 1
  fi
}

# Compares actual vs expected; used with check for values captured outside it
expect() {
  [[ "$1" == "$2" ]] || { echo "expected '$2', got '$1'"; return 1; }
}

# Load variable from the root .env
set -a; source "$(dirname "$0")/.env"; set +a

check "Port 5432 is open" nc -zv localhost 5432
check "Postgres is ready" docker compose exec -T postgres pg_isready -U "$SHORTENER_DB_USER" -d "$SHORTENER_DB_NAME"


# Test URL Shortener service
SHORTENER_BASE_URL="${SHORTENER_BASE_URL:-http://localhost:8080}"
SHORTENER_SAMPLE_URL="https://example.com/some/long/path?q=1"

echo "${BOLD}Shortener at ${SHORTENER_BASE_URL}${RESET}"

# 1. App is up
check "GET /actuator/health is UP" curl -sSf "${SHORTENER_BASE_URL}/actuator/health"

# 2. Shorten: expect 201 + Location header
read -r status location < <(
  curl -sS -o /dev/null -w '%{http_code} %header{location}\n' \
    -X POST "${SHORTENER_BASE_URL}/api/links" \
    -H 'Content-Type: application/json' \
    -d "{\"url\":\"${SHORTENER_SAMPLE_URL}\"}"
)
check "POST /api/links {url: ${SHORTENER_SAMPLE_URL}} returns 201" expect "$status" 201
check "POST /api/links returns Location: ${location:-<none>}" test -n "$location"

# 3. Redirect: expect 302 to the original URL (don't follow it)
read -r status redirect < <(
  curl -sS -o /dev/null -w '%{http_code} %{redirect_url}\n' "${SHORTENER_BASE_URL}${location}"
)
check "GET ${location} returns 302" expect "$status" 302
check "GET ${location} redirects to ${SHORTENER_SAMPLE_URL}" expect "$redirect" "$SHORTENER_SAMPLE_URL"

# 4. Unknown code: expect 404
status=$(curl -sS -o /dev/null -w '%{http_code}' "${SHORTENER_BASE_URL}/doesNotExist")
check "GET /doesNotExist returns 404" expect "$status" 404


echo "${GREEN}${BOLD}All checks passed${RESET}"
