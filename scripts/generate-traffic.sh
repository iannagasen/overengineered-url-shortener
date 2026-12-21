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

# A valid URL of varying length, skewed like real traffic: mostly short, a few long, rarely huge.
# Spreads values over the shortener.url.length buckets (50, 100, 200, 500, 1000, 2000)
random_url() {
  local roll=$(( RANDOM % 100 )) padding
  if   (( roll < 60 )); then padding=$(( RANDOM % 15 ))            # ~30 to 50 chars
  elif (( roll < 85 )); then padding=$(( 20 + RANDOM % 150 ))      # ~50 to 200
  elif (( roll < 95 )); then padding=$(( 170 + RANDOM % 300 ))     # ~200 to 500
  elif (( roll < 99 )); then padding=$(( 470 + RANDOM % 1500 ))    # ~500 to 2000
  else                       padding=$(( 2000 + RANDOM % 1000 ))   # above the largest bucket
  fi
  printf 'https://example.com/page/%d?ref=%s' "$RANDOM" "$(head -c "$padding" /dev/zero | tr '\0' 'a')"
}

create() {
  local headers
  headers=$(curl -s -o /dev/null -D - -X POST "${BASE_URL}/api/links" \
    -H 'Content-Type: application/json' \
    -d "{\"url\":\"$(random_url)\"}")
  record "POST $(awk 'NR==1 {print $2}' <<<"$headers")"
  local location
  location=$(grep -i '^location:' <<<"$headers" | tr -d '\r' | awk '{print $2}') || true
  [[ -n "$location" ]] && codes+=("${location##*/}")
}

# Request bodies with invalid URLs, at least one per rejection reason
invalid_bodies=(
  '{"url":null}'                    # blank
  '{"url":"   "}'                   # blank
  '{"url":"not a url"}'             # malformed
  '{"url":"https://"}'              # malformed
  '{"url":"example.com"}'           # missing_scheme
  '{"url":"ftp://example.com"}'     # unsupported_scheme
  '{"url":"javascript:alert(1)"}'   # unsupported_scheme
  '{"url":"http://exa_mple.com"}'   # invalid_host
)

create_invalid() {
  local body="${invalid_bodies[RANDOM % ${#invalid_bodies[@]}]}"
  record "POST $(curl -s -o /dev/null -w '%{http_code}' -X POST "${BASE_URL}/api/links" \
    -H 'Content-Type: application/json' -d "$body")"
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
  elif (( roll < 75 ));                     then resolve "${codes[RANDOM % ${#codes[@]}]}" # 55% redirect → 302
  elif (( roll < 90 ));                     then resolve "missing${RANDOM}"                # 15% unknown  → 404
  else                                           create_invalid                           # 10% bad url  → 400
  fi
  sleep "0.0$(( RANDOM % 10 ))"
done

echo
echo "Requests sent:"
for key in "${!count[@]}"; do printf '  %-10s %5d\n' "$key" "${count[$key]}"; done | sort
