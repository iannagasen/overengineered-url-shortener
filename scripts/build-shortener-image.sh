#!/usr/bin/env bash
# Builds the shortener image: jar with Gradle, then the Dockerfile (which expects a prebuilt jar).
# Used by Skaffold as a custom builder (skaffold.yaml), which sets IMAGE and PUSH_IMAGE.
#   Manual use: IMAGE=shortener:dev ./scripts/build-shortener-image.sh
set -euo pipefail

: "${IMAGE:?set IMAGE, e.g. IMAGE=shortener:dev}"

cd "$(dirname "$0")/.."

./gradlew :shortener:bootJar -q
docker build -f src/backend/shortener/Dockerfile -t "${IMAGE}" .

if [[ "${PUSH_IMAGE:-false}" == "true" ]]; then
  docker push "${IMAGE}"
fi
