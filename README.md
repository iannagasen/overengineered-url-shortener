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

Requires [kind](https://kind.sigs.k8s.io/) and `kubectl`. Manifests live in `infra/k8s` (Kustomize), namespace `url-shortener`.

1. Create the cluster:

```sh
kind create cluster --config infra/kind/cluster.yaml
kubectl get nodes                                      # check: Ready
```

2. Build the image and load it into kind:

```sh
./gradlew :shortener:bootJar
docker build -f src/backend/shortener/Dockerfile -t shortener:dev .
kind load docker-image shortener:dev --name url-shortener
```

3. Create the namespace and the Postgres Secret from `.env` (see [Setup](#setup)):

```sh
kubectl apply -f infra/k8s/namespace.yaml
kubectl create secret generic postgres-secret --from-env-file=.env -n url-shortener \
  --dry-run=client -o yaml | kubectl apply -f -
```

4. Deploy:

```sh
kubectl apply -k infra/k8s
kubectl get pods -n url-shortener                      # check: Running
```

5. Access and test:

```sh
kubectl port-forward -n url-shortener svc/shortener 8081:8080
SHORTENER_BASE_URL=http://localhost:8081 ./e2e_test.sh
```

> `e2e_test.sh` first checks the Docker Compose Postgres; those two checks fail when compose isn't running.

Optional: make `url-shortener` the default namespace, so `-n url-shortener` can be left out:

```sh
kubectl config set-context --current --namespace=url-shortener
```

After a code change, repeat step 2, then:

```sh
kubectl rollout restart deployment/shortener -n url-shortener
```

Delete everything:

```sh
kind delete cluster --name url-shortener
```

## Monitoring (Prometheus + Grafana)

Requires [Helm](https://helm.sh/) (see [docs/guides/helm.md](docs/guides/helm.md)) and the kind cluster above.

1. Install the monitoring stack:

```sh
helm repo add prometheus-community https://prometheus-community.github.io/helm-charts
helm repo update
helm upgrade --install monitoring prometheus-community/kube-prometheus-stack \
  -n observability --create-namespace \
  -f infra/observability/kube-prometheus-stack-values.yaml
kubectl get pods -n observability                      # check: Running
```

2. Open Prometheus at http://localhost:9090:

```sh
kubectl port-forward -n observability svc/monitoring-kube-prometheus-prometheus 9090:9090
```

3. Open Grafana at http://localhost:3000 (user `admin`):

```sh
kubectl get secret -n observability monitoring-grafana -o jsonpath='{.data.admin-password}' | base64 -d; echo
kubectl port-forward -n observability svc/monitoring-grafana 3000:80
```

Service names depend on the release name (`monitoring`); list them with `kubectl get svc -n observability`.

## Tests

```sh
./gradlew :shortener:test              # unit tests
./gradlew :shortener:integrationTest   # *IT classes, needs Docker (Testcontainers)
./gradlew :shortener:build             # both
./gradlew :shortener:build -x iT       # skip integration tests
```

Name integration test classes `*IT` so they run under `integrationTest`.
