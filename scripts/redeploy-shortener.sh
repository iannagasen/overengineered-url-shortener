#!/usr/bin/env bash
# Rebuild the shortener and redeploy it to the local kind cluster.
#   Usage: ./scripts/redeploy-shortener.sh
# Overridable: KIND_CLUSTER, NAMESPACE, IMAGE
set -euo pipefail

KIND_CLUSTER="${KIND_CLUSTER:-url-shortener}"
NAMESPACE="${NAMESPACE:-url-shortener}"
IMAGE="${IMAGE:-shortener:dev}"

# Always run from the repository root, wherever the script is called from
cd "$(dirname "$0")/.."

step() { echo; echo "==> $*"; }

step "Building jar"
./gradlew :shortener:bootJar -q

step "Building image ${IMAGE}"
docker build -q -f src/backend/shortener/Dockerfile -t "${IMAGE}" .

step "Loading image into kind cluster ${KIND_CLUSTER}"
kind load docker-image "${IMAGE}" --name "${KIND_CLUSTER}"

step "Restarting deployment/shortener in ${NAMESPACE}"
kubectl rollout restart deployment/shortener -n "${NAMESPACE}"
kubectl rollout status deployment/shortener -n "${NAMESPACE}" --timeout=180s

echo
echo "Done. Pods:"
kubectl get pods -n "${NAMESPACE}" -l app.kubernetes.io/name=shortener
