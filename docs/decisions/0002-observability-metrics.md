# 0002: Metrics with Prometheus and Grafana

- **Status:** Accepted
- **Date:** 2026-12-13

## Context

The shortener runs on kind, but there's no way to see if it's healthy, slow or failing beyond
`kubectl logs`. Metrics are the first observability signal to add; logs and traces come later.

## Decision

| Concern | Choice | Why |
|---|---|---|
| Metrics | **Prometheus** (pull) | the Kubernetes standard; Spring Boot exposes it via Micrometer at `/actuator/prometheus` |
| Dashboards | **Grafana** | works with Prometheus now and Loki/Tempo later |
| Install | **kube-prometheus-stack** Helm chart, release `monitoring`, namespace `observability`, chart version pinned | one chart: Prometheus Operator, Prometheus, Grafana, Alertmanager, node-exporter, kube-state-metrics, ready-made dashboards and alerts |
| Config | `infra/observability/kube-prometheus-stack-values.yaml` | settings in git, not `--set` |
| What to scrape | a **ServiceMonitor** per service, next to its manifests | the app team declares it; the Operator turns it into scrape config |
| Storage | 5Gi PVC, retention 7d / 4GB | survives Prometheus restarts |
| Dashboards | **dashboards as code**: exported JSON next to the service (`infra/k8s/<service>/dashboards/`), turned into a ConfigMap labeled `grafana_dashboard: "1"` by Kustomize | Grafana has no persistent storage; the chart's sidecar loads labeled ConfigMaps. Platform-wide dashboards later in `infra/observability/dashboards/` |
| kind control plane | controller-manager, scheduler, etcd, kube-proxy scraping **disabled** | kind binds them to localhost: always DOWN, noise |

## Alternatives

| Option | Why not (now) |
|---|---|
| Elastic stack (ECK) | logs and search first, metrics second; needs several GB of RAM. Possible later for logs |
| Grafana + Loki + Tempo | not instead of Prometheus but next to it: logs and traces are planned (roadmap) |
| Plain Prometheus chart | no Operator, no ServiceMonitors, no dashboards: more manual work |
| OpenTelemetry API instead of Micrometer | Spring's built-in metrics use Micrometer, and Boot's own OTel starter is Micrometer underneath. Plan: keep Micrometer in code, later export via OTLP to an OTel Collector and add tracing (roadmap row 6) |

## Consequences

- New services get metrics by exposing `/actuator/prometheus` and adding a ServiceMonitor with
  label `release: monitoring`.
- The stack is a cluster add-on, installed by `scripts/cluster-up.sh`, not by the app's dev loop.
  Later Argo CD manages it.
- New services get a dashboard the same way: a JSON file + `configMapGenerator` with the label.
- Notes: [ServiceMonitor](../notes/prometheus-servicemonitor.md), [values file](../notes/prometheus-helm-values.md), [dashboard](../notes/grafana-dashboard.md).
