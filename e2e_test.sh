#!/usr/bin/env bash
set -euo pipefail

# Colors (disabled when output is not a terminal or NO_COLOR is set)
if [[ -t 1 && -z "${NO_COLOR:-}" ]]; then
  GREEN=$'\033[0;32m'; RED=$'\033[0;31m'; YELLOW=$'\033[0;33m'; BOLD=$'\033[1m'; RESET=$'\033[0m'
else
  GREEN=""; RED=""; YELLOW=""; BOLD=""; RESET=""
fi

info() { echo "${YELLOW}==>${RESET} ${BOLD}$*${RESET}"; }
pass() { echo "${GREEN}✔ PASS${RESET} $*"; }
fail() { echo "${RED}✘ FAIL${RESET} $*" >&2; exit 1; }

# Runs a check command; prints PASS/FAIL with its description and output on failure
check() {
  local desc="$1"; shift
  info "$desc"
  local output
  if output=$("$@" 2>&1); then
    pass "$desc"
  else
    echo "${RED}${output}${RESET}" >&2
    fail "$desc"
  fi
}

# Load variable from the root .env
set -a; source "$(dirname "$0")/.env"; set +a

check "Port 5432 is open" nc -zv localhost 5432
check "Postgres is ready" docker compose exec -T postgres pg_isready -U "$SHORTENER_DB_USER" -d "$SHORTENER_DB_NAME"

echo "${GREEN}${BOLD}All checks passed${RESET}"
