#!/usr/bin/env bash
# Send random requests to the shortener, to have something to see in Prometheus/Grafana.
#   Usage: ./scripts/generate-traffic.sh [seconds]       (default 15)
# Needs the shortener reachable, e.g.:
#   kubectl port-forward -n url-shortener svc/shortener 8081:8080
# Overridable: SHORTENER_BASE_URL (default http://localhost:8081)
set -euo pipefail

DURATION="${1:-15}"
BASE_URL="${SHORTENER_BASE_URL:-http://localhost:8081}"

curl -sSf -o /dev/null "${BASE_URL}/actuator/health" \
  || { echo "Shortener not reachable at ${BASE_URL} (port-forward running?)"; exit 1; }

codes=()                # short codes created so far, to resolve later
declare -A count=()     # "METHOD status" -> number of requests

record() { count["$1"]=$(( ${count["$1"]:-0} + 1 )); }

create() {
  local headers
  headers=$(curl -s -o /dev/null -D - -X POST "${BASE_URL}/api/links" \
    -H 'Content-Type: application/json' \
    -d "{\"url\":\"https://example.com/page/${RANDOM}\"}")
  record "POST $(awk 'NR==1 {print $2}' <<<"$headers")"
  local location
  location=$(grep -i '^location:' <<<"$headers" | tr -d '\r' | awk '{print $2}') || true
  [[ -n "$location" ]] && codes+=("${location##*/}")
}

create_invalid() {
  record "POST $(curl -s -o /dev/null -w '%{http_code}' -X POST "${BASE_URL}/api/links" \
    -H 'Content-Type: application/json' -d '{"url":"not-a-url"}')"
}

resolve() {
  local code="$1"
  record "GET $(curl -s -o /dev/null -w '%{http_code}' "${BASE_URL}/${code}")"
}

echo "Sending random traffic to ${BASE_URL} for ${DURATION}s..."
end=$(( SECONDS + DURATION ))
while (( SECONDS < end )); do
  roll=$(( RANDOM % 100 ))
  if   (( roll < 20 || ${#codes[@]} == 0 )); then create                                    # 20% create   → 201
  elif (( roll < 80 ));                     then resolve "${codes[RANDOM % ${#codes[@]}]}" # 60% redirect → 302
  elif (( roll < 95 ));                     then resolve "missing${RANDOM}"                # 15% unknown  → 404
  else                                           create_invalid                           #  5% bad url  → 400
  fi
  sleep "0.0$(( RANDOM % 10 ))"
done

echo
echo "Requests sent:"
for key in "${!count[@]}"; do printf '  %-10s %5d\n' "$key" "${count[$key]}"; done | sort
