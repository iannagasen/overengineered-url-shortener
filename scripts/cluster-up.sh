#!/usr/bin/env bash
# One-time setup: kind cluster + monitoring stack (Prometheus, Grafana). Safe to run again.
# Then start the dev loop with: skaffold dev --port-forward
set -euo pipefail

CLUSTER="url-shortener"
CHART_VERSION="94.5.0"   # kube-prometheus-stack: pinned, so every cluster gets the same stack

cd "$(dirname "$0")/.."

if kind get clusters 2>/dev/null | grep -qx "${CLUSTER}"; then
  echo "==> kind cluster ${CLUSTER} already exists"
else
  echo "==> Creating kind cluster ${CLUSTER}"
  kind create cluster --config infra/kind/cluster.yaml
fi
kubectl config use-context "kind-${CLUSTER}"

# Cluster add-on, installed once (not part of the dev loop)
echo "==> Installing monitoring (kube-prometheus-stack ${CHART_VERSION})"
helm repo add prometheus-community https://prometheus-community.github.io/helm-charts --force-update >/dev/null
helm upgrade --install monitoring prometheus-community/kube-prometheus-stack \
  --version "${CHART_VERSION}" \
  -n observability --create-namespace \
  -f infra/observability/kube-prometheus-stack-values.yaml \
  --wait

echo
echo "Ready. Start the app with: skaffold dev --port-forward"
