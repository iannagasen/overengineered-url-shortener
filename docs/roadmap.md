# Motivation and roadmap

## Motivation

This project is for learning **platform engineering**: Kubernetes, CI/CD, observability and security.

At work I use Kubernetes and CI/CD pipelines every day, but I didn't build them. I want to understand that layer properly: what it takes to give app teams a platform where a service goes from "written" to "running in production, safely and visibly".

The URL shortener is only the vehicle. Business logic is deliberately kept simple so the effort goes into the platform around it.

## Approach: learn it by needing it

Studying Kubernetes on its own felt flat. Here, every platform topic is introduced only when the app runs into a problem that needs it:

> the app needs X → that forces learning platform topic Y

Each step stays small and ends with something working and verifiable.

## Target architecture

One Spring Boot link service grows into several microservices that talk over both REST (synchronous) and Kafka (asynchronous), loosely modeled on an enterprise touchpoint architecture:

```
            ┌──────────┐
 client ───▶│ gateway  │── REST ──▶ link ──▶ Postgres
            └──────────┘              │
                                      │ Kafka: link-clicked, link-created
                                      ▼
                         analytics ◀──┴──▶ notification
```

| Service | Role |
|---|---|
| **gateway** | Single entry point: routing, TLS, authentication |
| **link** | Creates short links and redirects (the current `shortener`) |
| **analytics** | Consumes click events, counts and reports usage |
| **notification** | Reacts to events (e.g. link created) and notifies |

## The five platform pillars

| Pillar | Question it answers for app teams | Tools here |
|---|---|---|
| Runtime | Where does my service run? | Docker, Kubernetes (kind), Kustomize, Helm |
| Delivery | How does my code get there? | GitHub Actions, then Azure Pipelines (CI); Argo CD (CD) |
| Observability | Is it healthy? Why is it slow or broken? | OpenTelemetry, Prometheus, Grafana, Loki, Tempo |
| Security | Is it safe? Who may talk to whom? | Image/dependency scanning, pod hardening, NetworkPolicies, secrets management |
| Developer experience | How fast can a team add a new service? | Skaffold, templates, shared config, docs |

The platform goal is not "add Prometheus to a service" but "every service gets metrics, traces and secure defaults without its team doing anything".

## Roadmap

| # | The app needs… | Platform topic | Status |
|---|---|---|---|
| 0 | a working link service | Spring Boot, Postgres, Flyway, tests (unit + Testcontainers) | ✅ Done |
| 1 | to run somewhere other than a laptop | Docker, Kubernetes basics, StatefulSet, Kustomize | ✅ Done |
| 2 | to show if it's healthy | **Metrics**: Micrometer, Prometheus, Grafana, Helm, ServiceMonitor, dashboards as code ([0002](decisions/0002-observability-metrics.md)) | ✅ Done |
| 3 | changes running on the cluster in seconds | **Dev loop**: Skaffold ([0003](decisions/0003-dev-loop-skaffold.md)) | ✅ Done |
| 4 | every change built, tested and packaged automatically | **CI**: GitHub Actions, then Azure Pipelines; image tags, registry; dependency + image scanning, e2e on kind ([0004](decisions/0004-ci-github-actions.md)) | 🚧 In progress, see [Row 4 checklist](#row-4-checklist-ci) |
| 5 | a second service: analytics counts clicks via events | Kafka on Kubernetes (Strimzi), service-to-service config | Planned |
| 6 | to know why a request was slow across services | **Observability**: OpenTelemetry Collector (OTLP), distributed tracing over REST + Kafka (Tempo), logs (Loki), alerting. Code keeps the Micrometer API; `spring-boot-starter-opentelemetry` switches the export to OTLP | Planned |
| 7 | one public entry point instead of port-forwards | Gateway service, Gateway API, TLS (Cloudflare Tunnel for the outside) | Planned |
| 8 | deploys without anyone running `kubectl` | **CD**: Argo CD (GitOps), environments via Kustomize overlays | Planned |
| 9 | services to trust only each other | **Security**: NetworkPolicies, pod security, secrets management, admission policies | Planned |
| 10 | notifications triggered by events | Kafka at scale: retries, dead-letter topics, schemas | Planned |
| 11 | to run in the cloud | Terraform, AKS or EKS, managed Postgres | Planned |

Some topics start earlier than their row, in small form: metrics came before tracing (row 2 before 6), scanning lands with CI (row 4), and pod hardening from row 9 already applies to every workload ([0005](decisions/0005-pod-security-baseline.md)).

### Row 4 checklist (CI)

Done:

- [x] `ci.yml`: shortener build, unit and integration tests; traffic-simulator `go vet`, `go test -race`, golangci-lint
- [x] Jobs run only for the service that changed (`paths-filter` + job outputs); editing `ci.yml` runs all of them
- [x] `lint.yml`: actionlint (workflows), hadolint (Dockerfiles), kubeconform and kube-linter (rendered Kustomize output)
- [x] Pod hardening, to make kube-linter pass ([0005](decisions/0005-pod-security-baseline.md))
- [x] Weekly scheduled run of both workflows; manual and scheduled runs check everything
- [x] `govulncheck` in the traffic-simulator job
- [x] Both images built and scanned with Trivy after their tests pass; results on the Security page, fixable HIGH/CRITICAL fail the job
- [x] Both images pushed to GHCR (`ghcr.io/iannagasen/overengineered-url-shortener/<service>:<commit sha>`), only on push to `main`, only after the scan passes
- [x] `.github/dependabot.yml`: `gradle`, `gomod`, `docker`, `docker-compose`, `github-actions`

To do:

- [ ] Spotless for Java formatting, run through `./gradlew check`
- [ ] GitHub settings: Dependabot alerts, secret scanning, push protection
- [ ] CodeQL (Java and Go; Java may need `build-mode: none` for JDK 26)
- [ ] SBOM for each image (Syft or Trivy)
- [ ] Decide package visibility in GHCR (public, or private with an `imagePullSecret`)
- [ ] **E2E on kind in CI**, manual trigger first: create a kind cluster in the runner, build and load the images, deploy `infra/k8s` (Secret from CI values), wait for the pods, run `e2e_test.sh` against the shortener. Needs a Kubernetes variant of the script's Postgres check (it checks Docker Compose today, see [0001](decisions/0001-kubernetes-deployment.md)). Maybe reuse `skaffold run`
- [ ] Pin third-party actions to commit SHAs
- [ ] Branch protection: CI and lint as required checks

## Related documents

- [Decisions](decisions/): architecture decision records
- [Guides](guides/): how things work: [Kustomize](guides/kustomize.md), [Helm](guides/helm.md), [Skaffold](guides/skaffold.md), [PromQL](guides/promql.md), [GitHub Actions](guides/github-actions.md)
- [Notes](notes/): what I did and learned, step by step
