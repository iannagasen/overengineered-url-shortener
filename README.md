# Overengineered URL Shortener

## Setup

1. Create a `.env` file in the project root:

```env
SHORTENER_DB_NAME=shortener
SHORTENER_DB_USER=shortener
SHORTENER_DB_PASSWORD=changeme
```

2. Start Postgres:

```sh
docker compose up -d postgres
```

3. Verify the setup:

```sh
./e2e_test.sh
```

4. Run the shortener service:

```sh
./gradlew :shortener:bootRun
```

## Run with Docker

```sh
./gradlew :shortener:bootJar && docker compose up -d --build
```

## Run on Kubernetes (kind)

Requires [kind](https://kind.sigs.k8s.io/), `kubectl`, [Helm](https://helm.sh/)
and [Skaffold](https://skaffold.dev/docs/install/), plus `.env` (see [Setup](#setup)).
Manifests live in `infra/k8s` (Kustomize), namespace `url-shortener`.
Guide: [docs/guides/skaffold.md](docs/guides/skaffold.md).

1. Create the cluster and install monitoring (once; safe to rerun):

```sh
./scripts/cluster-up.sh
```

2. Start the dev loop: builds, deploys, port-forwards, streams logs, and redeploys on every code change:

```sh
skaffold dev --port-forward
```

| What                   | URL                   |
|------------------------|-----------------------|
| Shortener              | http://localhost:8081 |
| Prometheus             | http://localhost:9090 |
| Grafana (user `admin`) | http://localhost:3001 |

Grafana password:

```sh
kubectl get secret -n observability monitoring-grafana -o jsonpath='{.data.admin-password}' | base64 -d; echo
```

Test it, or send random traffic for the graphs:

```sh
SHORTENER_BASE_URL=http://localhost:8081 ./e2e_test.sh
./scripts/generate-traffic.sh 60
```

> `e2e_test.sh` first checks the Docker Compose Postgres; those two checks fail when compose isn't running.

`Ctrl+C` stops the loop and removes the app; the Postgres data and the monitoring stack stay.
`skaffold run` deploys once without watching.

Delete everything:

```sh
kind delete cluster --name url-shortener
```

<details>
<summary>Manual steps (without Skaffold)</summary>

```sh
kind create cluster --config infra/kind/cluster.yaml

# Image
IMAGE=shortener:dev ./scripts/build-shortener-image.sh
kind load docker-image shortener:dev --name url-shortener

# Namespace + Postgres Secret from .env, then everything else
./scripts/create-dev-secret.sh
kubectl apply -k infra/k8s

# Access
kubectl port-forward -n url-shortener svc/shortener 8081:8080

# After a code change: rebuild + load the image, then
kubectl rollout restart deployment/shortener -n url-shortener
```

Monitoring by hand (what `cluster-up.sh` does; Helm basics: [docs/guides/helm.md](docs/guides/helm.md)):

```sh
helm repo add prometheus-community https://prometheus-community.github.io/helm-charts
helm upgrade --install monitoring prometheus-community/kube-prometheus-stack --version 94.5.0 \
  -n observability --create-namespace -f infra/observability/kube-prometheus-stack-values.yaml
kubectl port-forward -n observability svc/monitoring-kube-prometheus-prometheus 9090:9090
kubectl port-forward -n observability svc/monitoring-grafana 3001:80
```

</details>

## Tests

```sh
./gradlew :shortener:test              # unit tests
./gradlew :shortener:integrationTest   # *IT classes, needs Docker (Testcontainers)
./gradlew :shortener:build             # both
./gradlew :shortener:build -x iT       # skip integration tests
```

Name integration test classes `*IT` so they run under `integrationTest`.

## CI

GitHub Actions, in `.github/workflows/`:

| Workflow | Checks |
|---|---|
| `ci.yml` | shortener: unit and integration tests. traffic-simulator: `go vet`, `go test -race`, golangci-lint, govulncheck |
| image jobs in `ci.yml` | build each image, scan it with Trivy, push it to GHCR on `main`: `ghcr.io/iannagasen/overengineered-url-shortener/<service>:<commit sha>` |
| `lint.yml` | workflows (actionlint), Dockerfiles (hadolint), Kubernetes manifests (kubeconform, kube-linter) |

Both run on push to `main` and on pull requests, only for the parts that changed, plus weekly in full.
Run everything by hand: Actions tab → workflow → **Run workflow**.
Guide: [docs/guides/github-actions.md](docs/guides/github-actions.md).
