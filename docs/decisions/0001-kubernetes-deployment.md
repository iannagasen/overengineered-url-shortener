# 0001 — Kubernetes deployment

- **Status:** Proposed
- **Date:** 2026-12-06

## Context

The shortener runs locally via Docker Compose (Postgres + app). We want to run it on Kubernetes, starting with a local cluster, in a way that can grow into real environments later.

## Proposal

### Technology

| Concern | Choice | Why | Alternative |
|---|---|---|---|
| Local cluster | **kind** | Config as code, starts in seconds, same setup works in CI | Docker Desktop's built-in Kubernetes (simpler, not configurable as code) |
| Manifests | **Kustomize** | Built into `kubectl` (`kubectl apply -k`), plain YAML, `base/` + `overlays/` | **Helm**, if we need to publish charts or need heavy templating |
| Postgres | **StatefulSet** first, then **CloudNativePG** | StatefulSet teaches the basics; CloudNativePG adds failover and backups | Avoid Bitnami charts (free images moved to a "legacy" repository in 2025) |
| Image into kind | `kind load docker-image` | No registry needed; use a fixed tag, not `latest` | Local registry, once Tilt/Skaffold builds images |
| External access | `kubectl port-forward`, then **Gateway API** (e.g. Envoy Gateway) | Gateway API replaces Ingress; ingress-nginx is being retired | — |
| Secrets | Kustomize `secretGenerator` from `.env` | No plain-text secrets committed | Sealed Secrets / External Secrets for real environments |
| Dev loop | Later: **Tilt** or **Skaffold** | Rebuild and redeploy automatically on code change | — |

### Service discovery

No Eureka or Spring Cloud needed. Each Kubernetes Service gets a stable DNS name inside the cluster:

```
SPRING_DATASOURCE_URL=jdbc:postgresql://postgres:5432/shortener
```

Same idea as Compose, where the app reaches Postgres by the hostname `postgres`.

### Directory layout

```
deploy/
├── kind/
│   └── cluster.yaml              # kind cluster config (port mappings for later)
└── k8s/
    ├── base/                     # environment-neutral manifests
    │   ├── kustomization.yaml
    │   ├── shortener/
    │   │   ├── deployment.yaml   # probes, resources, env from ConfigMap/Secret
    │   │   ├── service.yaml      # ClusterIP :8080
    │   │   └── configmap.yaml    # SPRING_PROFILES_ACTIVE, datasource URL
    │   └── postgres/
    │       ├── statefulset.yaml  # + volumeClaimTemplate
    │       └── service.yaml      # stable DNS name "postgres"
    └── overlays/
        └── local/
            └── kustomization.yaml  # image tag, 1 replica, secretGenerator from .env
```

Later environments (`overlays/staging`, `overlays/prod`) override only what differs from `base/`.

#### Alternative: `infra/` umbrella (recommended if we target Azure/AWS)

`deploy/` only describes the workload. Moving to a cloud adds layers, so an `infra/` umbrella with one folder per layer scales better:

| Layer | Question | Tool | Cloud-specific? |
|---|---|---|---|
| Workload | How does the app run? | Kubernetes manifests (Kustomize) | No: same manifests on kind, AKS, EKS |
| Infrastructure | What does it run on? | Terraform / OpenTofu | Yes |
| Delivery | How do changes reach the cluster? | Argo CD (GitOps) | No |

```
infra/
├── k8s/                      # workload: cloud-agnostic
│   ├── base/
│   └── overlays/
│       ├── local/            # kind + in-cluster Postgres StatefulSet
│       ├── aks/              # Azure: ACR image, Azure Database for PostgreSQL
│       └── eks/              # AWS: ECR image, RDS
├── kind/
│   └── cluster.yaml
├── argocd/                   # delivery (later)
│   ├── bootstrap/            # root "app of apps", applied once by hand
│   ├── apps/                 # Application per environment
│   └── platform/             # third-party charts (CloudNativePG, Envoy Gateway, ...)
└── terraform/                # infrastructure (later)
    ├── modules/
    ├── azure/                # AKS, Azure Database for PostgreSQL, ACR
    └── aws/                  # EKS, RDS, ECR
```

In the cloud, Postgres would normally be the managed service; the StatefulSet then only lives in `overlays/local`. Only `infra/k8s` and `infra/kind` are needed for phase 1; the rest is added without restructuring.

### Spring Boot on Kubernetes

- **Probes:** `/actuator/health/liveness` and `/actuator/health/readiness` (both groups already exposed).
- **Graceful shutdown:** `server.shutdown=graceful` so in-flight requests finish when a pod stops.
- **Config via environment variables:** datasource URL in a ConfigMap, credentials in a Secret. A `k8s` Spring profile only if something truly differs.
- **Flyway with multiple replicas:** safe, since Flyway locks its history table. Move migrations to a Job only if startup time becomes a problem.
- **Resources:** set requests and a memory limit; the JVM sizes itself from the container's limit.

## Phases

1. **Minimal cluster:** kind, Kustomize base + local overlay, Postgres StatefulSet, shortener Deployment + Service. Reach it with `port-forward`, run `e2e_test.sh` with `SHORTENER_BASE_URL` (its Postgres check needs a Kubernetes variant).
2. **Ingress:** Gateway API with Envoy Gateway, plus kind port mappings so `localhost` reaches the cluster.
3. **Dev loop:** Tilt or Skaffold.
4. **Overengineering:** CloudNativePG, HorizontalPodAutoscaler, observability (OpenTelemetry + Prometheus), CI that builds the jar and image and deploys to kind.

## Open decisions

- [ ] kind or Docker Desktop Kubernetes? *(proposed: kind)*
- [ ] Kustomize or Helm? *(proposed: Kustomize)*
- [ ] Postgres: plain StatefulSet first, or CloudNativePG directly? *(proposed: StatefulSet first)*
- [ ] Top-level folder: `deploy/` or `infra/`? *(proposed: `infra/`, if Azure/AWS are on the roadmap)*
- [ ] GitOps after phase 1: Argo CD or Flux? *(proposed: Argo CD, for its UI)*

Once decided, update **Status** to *Accepted* and record the choices here.
