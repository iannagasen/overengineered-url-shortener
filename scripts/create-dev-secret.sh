#!/usr/bin/env bash
# Creates the url-shortener namespace and the postgres-secret from .env. Safe to run again.
# Runs as a Skaffold hook before deploying Postgres (skaffold.yaml).
set -euo pipefail

NAMESPACE="${NAMESPACE:-url-shortener}"

cd "$(dirname "$0")/.."
[[ -f .env ]] || { echo ".env not found: see README, Setup" >&2; exit 1; }

kubectl create namespace "${NAMESPACE}" --dry-run=client -o yaml | kubectl apply -f -
kubectl create secret generic postgres-secret --from-env-file=.env -n "${NAMESPACE}" \
  --dry-run=client -o yaml | kubectl apply -f -
