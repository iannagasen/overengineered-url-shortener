# Configuring kube-prometheus-stack with a values file

Notes from the first real change to the chart: give Prometheus a disk, and remove the
targets that were always DOWN on kind.
Before this: [Scraping the shortener with Prometheus](prometheus-servicemonitor.md).

## The problems

After installing the chart with its defaults:

| Problem                                                                                   | Why                                                                                                                |
|-------------------------------------------------------------------------------------------|--------------------------------------------------------------------------------------------------------------------|
| **4 targets always DOWN**: kube-controller-manager, kube-scheduler, kube-etcd, kube-proxy | kind binds their metrics to `127.0.0.1` inside the node. Prometheus connects to the node IP → `connection refused` |
| Their alerts always firing (`KubeSchedulerDown`, `etcdMembersDown`, ...)                  | same cause: noise you learn to ignore                                                                              |
| **Metrics lost on every Prometheus restart**                                              | default storage is an `emptyDir`, which lives and dies with the pod                                                |
| No size limit on stored data                                                              | default `retentionSize` is empty                                                                                   |

## How a values file works

A chart ships a big YAML with **every setting and its default** (~6,000 lines for this one):

```sh
helm show values prometheus-community/kube-prometheus-stack > /tmp/kps-defaults.yaml
```

Your values file only **overrides** some of them. Everything you leave out keeps the default.

Finding a setting:

1. Search the defaults (`grep -n`, or Ctrl+F in the editor).
2. Look at the indentation to find its **parents**. `storageSpec` is indented 4 spaces, so it
   lives under `prometheus:` → `prometheusSpec:`. Written as a path: `prometheus.prometheusSpec.storageSpec`.
3. Copy it into your values file **with all its parent keys**, and change the value.
4. Read the comments around it: the chart often has a commented example (it did for `storageSpec`).

> **Trap:** `grep retention:` finds several matches. The first one (`120h`) belongs to
> **Alertmanager** (`alertmanager.alertmanagerSpec.retention`), not Prometheus (`10d`).
> Always check which parent a key is under.

> **Trap:** save the defaults to `/tmp`, not the repo, or it ends up in a commit.

## The values file

`infra/observability/kube-prometheus-stack-values.yaml`:

```yaml
prometheus:
  prometheusSpec:
    retention: 7d          # delete data older than 7 days...
    retentionSize: 4GB     # ...or when it uses more than 4GB, whichever comes first
    storageSpec:
      volumeClaimTemplate:
        spec:
          accessModes: [ "ReadWriteOnce" ]
          resources:
            requests:
              storage: 5Gi

kubeControllerManager:
  enabled: false
kubeEtcd:
  enabled: false
kubeScheduler:
  enabled: false
kubeProxy:
  enabled: false
```

Why each value:

| Setting                               | Why                                                                                                                                         |
|---------------------------------------|---------------------------------------------------------------------------------------------------------------------------------------------|
| `storageSpec.volumeClaimTemplate`     | same idea as the Postgres StatefulSet: each Prometheus pod gets its own PVC, kept across restarts                                           |
| no `storageClassName`                 | uses the cluster's default class (`kubectl get storageclass` → `standard` on kind). The chart's example says `gluster`, which we don't have |
| `retentionSize: 4GB` < `storage: 5Gi` | if the disk fills before the size limit kicks in, Prometheus fails. Leave headroom                                                          |
| `retention: 7d`                       | plenty for a local cluster                                                                                                                  |
| `enabled: false` (×4)                 | removes their ServiceMonitors **and** their alert rules. Apps, nodes, pods, kube-state-metrics and the API server are still scraped         |

Managed clusters (AKS/EKS/GKE) usually don't let you scrape these control-plane components
either, so disabling them is close to the real world. To keep them on kind, you'd bind them to
`0.0.0.0` via `kubeadmConfigPatches` in `infra/kind/cluster.yaml` and recreate the cluster.

## Steps

### 1. Preview before applying

`helm template` renders the chart locally with your values. Nothing touches the cluster:

```sh
helm template monitoring prometheus-community/kube-prometheus-stack -n observability \
  -f infra/observability/kube-prometheus-stack-values.yaml | grep -A8 volumeClaimTemplate
```

Comparing the rendered output before and after: ServiceMonitors went from **13 to 9**, and the
`volumeClaimTemplate` with `5Gi` appeared.

### 2. Apply

The same command as the install. `upgrade --install` upgrades if the release exists:

```sh
helm upgrade --install monitoring prometheus-community/kube-prometheus-stack \
  -n observability -f infra/observability/kube-prometheus-stack-values.yaml
```

Every upgrade is a new **revision** (`helm history monitoring -n observability`), and
`helm rollback monitoring 1 -n observability` goes back.

Changing storage recreates the Prometheus pod with the new volume: the metrics collected
until then (in the emptyDir) are gone. One time only.

### 3. Check

```sh
helm list -n observability                      # REVISION 2
helm get values monitoring -n observability     # the values Helm used
kubectl get pvc -n observability                # 5Gi, Bound, standard
kubectl get prometheus -n observability -o jsonpath='{.items[0].spec.retention} {.items[0].spec.retentionSize}'
# 7d 4GB
```

![helm list: revision 2](../images/helm-list-revision-2.png)

`REVISION 2`: the install was revision 1, this upgrade is 2.

The PVC name looks long, but it's the StatefulSet pattern `<template name>-<pod name>`:

```
prometheus-monitoring-kube-prometheus-prometheus-db - prometheus-monitoring-kube-prometheus-prometheus-0
            volumeClaimTemplate name                                  pod name
```

Same as Postgres: `shortener-postgres-data` + `postgres-0` → `shortener-postgres-data-postgres-0`.
Prometheus runs as a StatefulSet too (created by the Operator from the `Prometheus` resource).

In Prometheus: **Status → Target health**: all **14** targets UP, none DOWN.

![Target health: all UP](../images/prometheus-targets-all-up.png)

No `kube-controller-manager`, `kube-scheduler`, `kube-etcd` or `kube-proxy` anymore, and
everything left is green, including `serviceMonitor/url-shortener/shortener/0`.

### 4. Test persistence

Delete the Prometheus pod. The StatefulSet recreates it and reattaches the same PVC:

```sh
kubectl delete pod -n observability prometheus-monitoring-kube-prometheus-prometheus-0
kubectl get pods -n observability -w
# on a dedicated terminal tab
kubectl port-forward -n observability svc/monitoring-kube-prometheus-prometheus 9090:9090
```

Then graph something over the last hour, e.g.
`jvm_memory_used_bytes{application="shortener", area="heap"}`. The data from **before** the
delete is still there; there's only a short gap while the pod restarted.

## What I learned

- **Values file = overrides only.** The chart's defaults are the documentation:
  `helm show values`, search, copy the key with its parents.
- **Nesting is the address.** `prometheus.prometheusSpec.storageSpec` = the indentation path.
  The same key name can exist under different parents (`retention`).
- **`helm template` previews**, `helm upgrade --install` applies, every change is a revision you
  can roll back.
- **emptyDir vs PVC.** emptyDir dies with the pod; a PVC from a `volumeClaimTemplate` survives it.
- **Retention by time and size.** Whichever limit hits first deletes the oldest data; keep the
  size limit below the volume.
- **Remove noise instead of ignoring it.** Targets that can never be UP and alerts that always
  fire train you to ignore red.

## Next

- Grafana dashboard for the shortener (then dashboards as code)
- Alerting with a `PrometheusRule` (e.g. shortener down: `up{job="shortener"} == 0`)
