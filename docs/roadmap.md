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
| 7 | one public entry point instead of port-forwards | Gateway service, Gateway API, TLS (Cloudflare Tunnel for the outside). The tunnel part is pulled forward into row 8's stage 2 | Planned |
| 8 | deploys without anyone running `kubectl` | **CD**: Argo CD (GitOps), environments via Kustomize overlays ([0006](decisions/0006-cd-argo-cd.md)) | 🚧 In progress, see [Row 8 checklist](#row-8-checklist-cd) |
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
- [x] Both GHCR packages public, so a cluster can pull without credentials
- [x] GitHub settings: Dependabot alerts, secret scanning, push protection

To do:

- [ ] Spotless for Java formatting, run through `./gradlew check`
- [ ] CodeQL (Java and Go; Java may need `build-mode: none` for JDK 26)
- [ ] SBOM for each image (Syft or Trivy)
- [ ] **E2E on kind in CI**, manual trigger first: create a kind cluster in the runner, build and load the images, deploy `infra/k8s` (Secret from CI values), wait for the pods, run `e2e_test.sh` against the shortener. Needs a Kubernetes variant of the script's Postgres check (it checks Docker Compose today, see [0001](decisions/0001-kubernetes-deployment.md)). Maybe reuse `skaffold run`
- [ ] Pin third-party actions to commit SHAs
- [ ] Branch protection: CI and lint as required checks

### Row 8 checklist (CD)

Goal: the shortener runs on the mini PC at our own domain, deployed by Argo CD from the GHCR images,
without anyone running `kubectl`. Two stages: learn it on the existing kind cluster, then the
always-on setup. Decision: [0006](decisions/0006-cd-argo-cd.md).

**Stage 1: Argo CD on the kind cluster**

- [x] Install Argo CD in its own `argocd` namespace (Helm chart `argo/argo-cd` 10.20.12, values in `infra/argocd/argocd-values.yaml`)
- [x] Open the UI (port-forward), log in, change the initial admin password
- [x] Overlays per app in `infra/k8s/overlays/local/` (`shortener/` with postgres, `traffic-simulator/`), image swapped for the GHCR one by commit SHA tag; the base keeps `shortener:dev` for Skaffold
- [x] Postgres Secret created by hand once (`scripts/create-dev-secret.sh`, stage 1 only)
- [x] First Application `shortener` (`infra/argocd/apps/shortener.yaml`, postgres + shortener from the overlay), manual sync. Learned: a wrong tag syncs fine (Synced) but the pod hangs in `ImagePullBackOff` (Progressing, then Degraded); the fix is a new commit, not `kubectl`
- [x] traffic-simulator as its own child Application. Skaffold no longer deploys to this cluster: it would fight self-heal
- [ ] Split postgres into its own Application once there are several; Postgres first (sync waves or retries)
- [x] Turn on auto-sync, self-heal and prune; proved by deleting the Service and swapping the image with `kubectl`, Argo CD put both back. Only fields written in Git are guarded (no `replicas:` in Git, so `kubectl scale` sticks)
- [x] App of apps: `infra/argocd/root.yaml` (applied by hand once) watches `infra/argocd/apps/`, so every child Application is managed from Git. Children have no resources finalizer, so removing one never deletes its workloads or data
- [x] New image → new tag in Git: the `update-tags` CI job writes the commit SHA into the overlay and commits it as `github-actions[bot]` (chosen over Image Updater, see [0006](decisions/0006-cd-argo-cd.md))
- [x] Prove the full loop: push `4139186`, CI built and pushed both images, the bot committed the tags (`228fc51`), Argo CD deployed them with nobody running `kubectl`
- [x] Rollback by `git revert` of a tag commit: reverting `228fc51` put both previous images back within minutes; Kubernetes reused the old ReplicaSets
- [ ] Dev cluster for the Skaffold loop, so Skaffold and Argo CD never share a cluster (decided over a separate namespace or Docker Compose: costs ~1 to 1.5 GB, and this machine has ~32 GB free):
  - `infra/kind/dev-cluster.yaml` (`name: url-shortener-dev`)
  - `scripts/dev-cluster-up.sh`: lean by default (only the Prometheus Operator CRDs, so the ServiceMonitors apply), `--monitoring` installs the full kube-prometheus-stack for work on metrics and dashboards
  - Postgres Secret via `scripts/create-dev-secret.sh` against the dev cluster
  - `deploy.kubeContext: kind-url-shortener-dev` in every `skaffold.yaml` module, so Skaffold can't touch the Argo CD cluster (its Ctrl+C cleanup would delete what Argo CD manages)

**Stage 2: always on, at our domain**

- [ ] Decide how the mini PC keeps the cluster up: WSL2 stops when idle and Windows may sleep (options: k3s in WSL2 with keep-alive settings, k3s on Linux directly, Docker Desktop's Kubernetes); write it down as an ADR
- [ ] Install the cluster (likely k3s) and Argo CD on it, from the same Git config. Migration notes:
  - New overlay `infra/k8s/overlays/home/` next to `local/`, its own child Applications
  - Storage needs no change: the Postgres StatefulSet uses the default StorageClass (`standard` on kind, `local-path` on k3s, same provisioner)
  - k3s ships Traefik and ServiceLB: decide to keep or disable them at install (the tunnel may make them unnecessary)
  - Postgres data doesn't move with the cluster: `pg_dump` / restore if it matters, or start fresh
  - Sealed Secrets keys live in the cluster: back up the key and restore it, or re-seal, when moving
- [ ] Sealed Secrets (or External Secrets): the Postgres Secret encrypted in Git, nothing created by hand
- [ ] cloudflared in the cluster: Cloudflare Tunnel from our domain to the shortener Service (tunnel token as a sealed secret)
- [ ] Monitoring stack under Argo CD too (today `cluster-up.sh` installs it with Helm)
- [ ] Central monitoring for several clusters: the mini PC holds Prometheus (or Thanos/Mimir) and Grafana; every other cluster runs Prometheus in agent mode and sends with `remote_write`, each tagged with `external_labels: {cluster: <name>}`, so one Grafana shows all clusters through a cluster dropdown. Direction matters: dev sends to prod, prod never depends on dev. (Simpler fallback: one Grafana with a Prometheus data source per cluster)
- [ ] Backups for the Postgres volume (it's real data now)
- [ ] Update README: how to reach the app, how a deploy happens

**Later (with row 8's "environments")**

- [ ] Separate environments via overlays (e.g. `local` kind vs `home` mini PC)
- [ ] Notifications on sync failures (Argo CD notifications to email/Discord/Slack)

## Related documents

- [Decisions](decisions/): architecture decision records
- [Guides](guides/): how things work: [Kustomize](guides/kustomize.md), [Helm](guides/helm.md), [Skaffold](guides/skaffold.md), [PromQL](guides/promql.md), [GitHub Actions](guides/github-actions.md)
- [Notes](notes/): what I did and learned, step by step
