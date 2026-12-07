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
| Runtime | Where does my service run? | Docker, Kubernetes (kind), Kustomize |
| Delivery | How does my code get there? | Azure Pipelines (CI), Argo CD (CD) |
| Observability | Is it healthy? Why is it slow or broken? | OpenTelemetry, Prometheus, Grafana, Loki, Tempo |
| Security | Is it safe? Who may talk to whom? | Image/dependency scanning, pod hardening, NetworkPolicies, secrets management |
| Developer experience | How fast can a team add a new service? | Templates, shared config, docs |

The platform goal is not "add Prometheus to a service" but "every service gets metrics, traces and secure defaults without its team doing anything".

## Roadmap

| # | The app needs… | Platform topic | Status |
|---|---|---|---|
| 0 | a working link service | Spring Boot, Postgres, Flyway, tests (unit + Testcontainers) | ✅ Done |
| 1 | to run somewhere other than a laptop | Docker, Kubernetes basics, StatefulSet, Kustomize | ✅ Done |
| 2 | every change built, tested and packaged automatically | **CI: Azure Pipelines**, image tags, registry; dependency + image scanning | ⏭ Next |
| 3 | a second service: analytics counts clicks via events | Kafka on Kubernetes (Strimzi), service-to-service config | Planned |
| 4 | to know why a request was slow across services | **Observability**: OpenTelemetry, distributed tracing over REST + Kafka, Grafana | Planned |
| 5 | one public entry point instead of port-forwards | Gateway service, Gateway API, TLS | Planned |
| 6 | deploys without anyone running `kubectl` | **CD**: Argo CD (GitOps), environments via Kustomize overlays | Planned |
| 7 | services to trust only each other | **Security**: NetworkPolicies, pod security, secrets management, admission policies | Planned |
| 8 | notifications triggered by events | Kafka at scale: retries, dead-letter topics, schemas | Planned |
| 9 | to run in the cloud | Terraform, AKS or EKS, managed Postgres | Planned |

Some topics start earlier than their row, in small form: scanning lands with CI (row 2), pod hardening and metrics apply to a single service already.

## Related documents

- [Decisions](decisions/): architecture decision records
- [Guides](guides/): how things work, e.g. [Kustomize](guides/kustomize.md)
