# Scraping the shortener with Prometheus

Notes from getting the shortener's metrics into Prometheus on kind.
Install steps: see the README's *Monitoring* section and [the Helm guide](../guides/helm.md).

## The big picture

Prometheus **pulls** metrics (it "scrapes" them). Every 15s it does an HTTP GET to
`/actuator/prometheus` on each pod, and stores every number with a timestamp.
Your app never sends anything; it only exposes the numbers.

How Prometheus finds the pod:

```
ServiceMonitor ──(label release: monitoring)──► picked up by Prometheus Operator
      │
      │ selector: app.kubernetes.io/name=shortener
      ▼
Service "shortener" ──(selector)──► EndpointSlice ──► Pod IPs
      │
      │ port "http", path /actuator/prometheus
      ▼
Prometheus scrapes  http://<pod-ip>:8080/actuator/prometheus
```

Three different label matches, each with its own job:

| Who matches                 | On what                                 | Why                                                                                |
|-----------------------------|-----------------------------------------|------------------------------------------------------------------------------------|
| Prometheus → ServiceMonitor | `release: monitoring`                   | Prometheus only watches ServiceMonitors with this label (`serviceMonitorSelector`) |
| ServiceMonitor → Service    | the Service's **own** `metadata.labels` | Which Services to scrape                                                           |
| Service → Pods              | the Service's `spec.selector`           | Which pods are behind the Service                                                  |

The ServiceMonitor scrapes **each pod**, not the Service. The Service is only used to
find the pods, so with 3 replicas you get 3 targets.

## Steps

### 1. Expose metrics from the app

- Dependency `micrometer-registry-prometheus`
- `application.yaml`: `management.endpoints.web.exposure.include: health,prometheus`,
  tag `application: shortener`, and histograms for `http.server.requests`

![application.yaml metrics config](../images/application-yaml-metrics.png)

### 2. Redeploy the image

The pod was still running the old image, so `/actuator/prometheus` didn't exist.

```sh
./scripts/redeploy-shortener.sh
```

> Later replaced by Skaffold: `skaffold dev` rebuilds and redeploys on every change.

Check from outside the pod (through the API server's Service proxy):

```sh
kubectl get --raw "/api/v1/namespaces/url-shortener/services/shortener:http/proxy/actuator/prometheus" | head -3
```

### 3. Label the Service

`infra/k8s/shortener/service.yaml`:

```yaml
metadata:
  name: shortener
  labels:
    app.kubernetes.io/name: shortener   # what the ServiceMonitor selects
```

Why this label? The ServiceMonitor only needs *some* label on the Service to select,
so `scrape: "true"` would work too. `app.kubernetes.io/name` is the Kubernetes
[recommended label](https://kubernetes.io/docs/concepts/overview/working-with-objects/common-labels/)
for "which app is this". The Deployment, pods and Service selector already use it, and
tools (Helm charts, Argo CD, Grafana dashboards) understand it. Give every future service
this label plus a port named `http`, and the same ServiceMonitor pattern works for all of them.

Why `release: monitoring` on the ServiceMonitor (step 4)? That one is **required**: the
chart sets Prometheus to watch only ServiceMonitors labeled `release: <Helm release name>`:

```sh
kubectl get prometheus -n observability -o jsonpath='{.items[0].spec.serviceMonitorSelector}'
# {"matchLabels":{"release":"monitoring"}}
```

This keeps several Prometheus instances in one cluster from scraping each other's targets.
`monitoring` is the name we gave the release in `helm upgrade --install monitoring ...`.
To accept every ServiceMonitor instead, set
`prometheus.prometheusSpec.serviceMonitorSelectorNilUsesHelmValues: false` in the values file.

### 4. Write the ServiceMonitor

`infra/k8s/shortener/servicemonitor.yaml`, added to `kustomization.yaml`:

```yaml
apiVersion: monitoring.coreos.com/v1
kind: ServiceMonitor
metadata:
  name: shortener
  labels:
    release: monitoring          # Helm release name: helm list -n observability
spec:
  selector:
    matchLabels:
      app.kubernetes.io/name: shortener   # the Service's label (step 3)
  endpoints:
    - port: http                 # the Service port's NAME, not 8080
      path: /actuator/prometheus # where Actuator serves metrics
      interval: 15s              # how often to scrape
```

Where each value comes from:

| Field         | Source                                                      | Check with                                                                       |
|---------------|-------------------------------------------------------------|----------------------------------------------------------------------------------|
| `release`     | the release name in `helm upgrade --install monitoring ...` | `helm list -n observability`                                                     |
| `matchLabels` | the Service's `metadata.labels`                             | `kubectl get svc shortener -n url-shortener --show-labels`                       |
| `port`        | the Service's `spec.ports[].name`                           | `kubectl get svc shortener -n url-shortener -o jsonpath='{.spec.ports[*].name}'` |
| `path`        | Actuator: `/actuator/<endpoint>`                            | the `kubectl get --raw` check in step 2                                          |

What is a ServiceMonitor? It's not a built-in Kubernetes kind. It's a **CRD**
(Custom Resource Definition) installed by kube-prometheus-stack. The **Prometheus
Operator** watches ServiceMonitors and turns them into Prometheus scrape config, so you
never edit `prometheus.yml` by hand.

### 5. Apply

```sh
kubectl diff -k infra/k8s
kubectl apply -k infra/k8s
kubectl get servicemonitor -n url-shortener
```

### 6. Check the target

```sh
kubectl port-forward -n observability svc/monitoring-kube-prometheus-prometheus 9090:9090
```

Open http://localhost:9090 → **Status → Target health**.

![Target health: shortener UP](../images/prometheus-target-health.png)

Reading it:

- **Endpoint** `http://10.244.0.12:8080/actuator/prometheus`: Prometheus scrapes the **pod IP**
  directly, not the Service. The Service was only used to find the pod.
- **1 / 1 up**: one pod behind the Service, one target. With 3 replicas this would be `3 / 3`.
- **Last scrape** ~13s ago, took 4ms: it repeats every 15s (`interval: 15s`).
- **Labels**: added by Prometheus from Kubernetes (see below).

## Why the target is called `serviceMonitor/url-shortener/shortener/0`

It's the scrape **job** the Operator generated:

```
serviceMonitor / url-shortener / shortener / 0
     kind         namespace       name     index in spec.endpoints
```

`0` is the first (and only) entry in `endpoints:`. If you add a second endpoint
(e.g. another port), it becomes `.../1`.

Each scraped series also gets labels describing where it came from:

```
job="shortener"  namespace="url-shortener"  service="shortener"
pod="shortener-55bd4c7669-tkngn"  container="shortener"
endpoint="http"  instance="10.244.0.12:8080"
```

That's why you can filter by `pod` or `namespace` without the app knowing anything about Kubernetes.

![Heap metric: app labels + Kubernetes labels added by Prometheus](../images/prometheus-heap-labels-table.png)

In each row, `application`, `area` and `id` come from the **app**; `container`, `endpoint`,
`instance`, `job`, `namespace`, `pod` and `service` were added by **Prometheus**.

There are 3 rows because the JVM heap has 3 pools (`id`): Eden Space, Survivor Space and
Tenured Gen. One metric name + a unique set of labels = one **time series**.

## Queries

Go to **Query** in Prometheus, run each one and switch to the **Graph** tab.

**Is the scrape working?** Every target gets `up` for free: `1` = scraped OK, `0` = failed.

```promql
up{job="shortener"}
```

![up query](../images/prometheus-up-query.png)

`up` has only the Prometheus-added labels: no `application`, because the app never sends
`up`. Prometheus creates it for every scrape, even a failed one. That makes it the metric
to alert on ("target down"): when the app is down, all its own metrics just disappear.

**JVM heap**: proves the app's own metrics arrive (only exists if the scrape works).

```promql
jvm_memory_used_bytes{application="shortener", area="heap"}
```

![Heap graph](../images/prometheus-heap-graph.png)

- **Green (Eden Space), sawtooth**: new objects fill Eden, then **garbage collection** empties
  it (the sharp drops, about every 5 min). This is normal.
- **Teal (Survivor Space)**: short-lived holding area between GCs; stays small.
- **Red (Tenured Gen), flat**: long-lived objects. Flat means nothing piles up. A line that
  keeps climbing, even after GCs, is what a **memory leak** looks like.
- The graph starts at ~16:41: that's when the ServiceMonitor was applied. Prometheus has no
  data before it started scraping (no backfill).
- All of it is ~35 MB, far below the 768Mi container limit. Useful later to right-size
  `resources` in the Deployment.

**Requests per second**, by status (send some requests or run `e2e_test.sh` first or better run
`./scripts/generate-traffic.sh`):

```promql
sum by (status) (rate(http_server_requests_seconds_count{application="shortener"}[1m]))
```

![Request rate by status](../images/prometheus-request-rate.png)

`_count` is a counter that only goes up; `rate()` turns it into "per second".

- **Flat ~0.2 req/s of `200` since 16:41**: nobody used the app, so who is calling? The
  **kubelet's probes** (`/actuator/health/**`, ~0.14/s) and **Prometheus's own scrapes**
  (`/actuator/prometheus`, every 15s ≈ 0.07/s). Actuator endpoints are counted too.
  Check with `sum by (uri, status) (rate(http_server_requests_seconds_count{application="shortener"}[5m]))`.
- **Spike at ~17:07**: `generate-traffic.sh`. Mostly `302` (red), then `201` (teal), plus
  `404` and `400`, roughly the script's 60/20/15/5 mix.
- The spike is lower and wider than the real traffic: `rate(...[1m])` averages over 1 minute,
  so a 15s burst is spread over 1 minute.
- The graph is **Stacked**: the top edge is the total, each band is one status.

**p95 latency**: needs the histogram we enabled in `application.yaml`.

```promql
histogram_quantile(0.95, sum by (le) (rate(http_server_requests_seconds_bucket{application="shortener"}[5m])))
```

![p95 latency](../images/prometheus-p95-latency.png)

- 95% of requests finish faster than this line. The unit is **seconds**: `8.000m` = 8 ms.
- **~25 ms at 16:41**, then ~5–7 ms: the first requests after the restart are slow (JVM warm-up,
  JIT compiling, opening DB connections). After that, the app is fast.
- The legend is `{}`: `sum by (le)` drops all labels except `le`, and `histogram_quantile`
  then drops `le`. One line for the whole app.
- The traffic spike barely moves it: a few req/s is nothing for this app.

**DB connections in use** (HikariCP pool):

```promql
hikaricp_connections_active{application="shortener"}
```

![HikariCP active connections](../images/prometheus-hikari-active.png)

Flat at **0** (the line sits on the x-axis), even during the traffic spike. Not broken.

**Why 0?** `hikaricp_connections_active` is a **gauge**: "how many connections are in use
**right now**". Prometheus only reads it at scrape time, every 15s. A connection is in use
for ~3 ms per request, then goes back to the pool:

```
connection in use:  |  |   | ||  |   |  |  |   |      (each | ≈ 3 ms)
scrape:             ^               ^               ^  (every 15 s)
value seen:         0               0               0
```

The chance a scrape lands inside one of those 3 ms windows is tiny, so every sample is 0.
The numbers prove it (1 hour, including the traffic spike):

| Query                                                    | Result  | Meaning                                  |
|----------------------------------------------------------|---------|------------------------------------------|
| `increase(hikaricp_connections_usage_seconds_count[1h])` | ~352    | connections were borrowed 352 times      |
| `hikaricp_connections_usage_seconds_sum`                 | ~1.06 s | all of them together were busy ~1 second |
| `max_over_time(hikaricp_connections_active[1h])`         | 0       | no scrape ever caught one in use         |

To **see** the DB activity, use the counter instead:

```promql
rate(hikaricp_connections_usage_seconds_count{application="shortener"}[1m])
```

![HikariCP connection borrows per second](../images/prometheus-hikari-usage-rate.png)

Same hour, same app: the counter shows both traffic runs (a short test at ~17:05, the 15s
run at ~17:07), while the `active` gauge above stayed at 0. Between runs it's 0 for real:
the probes (`/actuator/health/liveness`, `/readiness`) don't touch the database.

That one shows the spike: connection borrows per second. `active` only becomes useful under
real load or slow queries, when connections stay busy long enough to be seen, e.g. close to
the pool size (`hikaricp_connections`, 10 by default) means the pool is the bottleneck.

## Metric types: counter, gauge, histogram

Every metric in `/actuator/prometheus` has a type (`# TYPE ...` line above it):

| Type          | What it is                                                     | Goes                                | Examples                                                                         | How to query                                                   |
|---------------|----------------------------------------------------------------|-------------------------------------|----------------------------------------------------------------------------------|----------------------------------------------------------------|
| **Counter**   | a running total since the app started                          | only **up** (reset to 0 on restart) | `http_server_requests_seconds_count`, `hikaricp_connections_usage_seconds_count` | `rate(x[1m])` = per second, `increase(x[1h])` = how many in 1h |
| **Gauge**     | a value **right now**                                          | up **and** down                     | `jvm_memory_used_bytes`, `hikaricp_connections_active`                           | as is, or `max_over_time(x[5m])`                               |
| **Histogram** | counts per bucket (`le` = "less or equal") + `_count` + `_sum` | buckets are counters                | `http_server_requests_seconds_bucket`                                            | `histogram_quantile(0.95, ...)` for p95                        |

The key difference: **a counter never misses anything.** Every event adds 1, so even if
it happened between two scrapes, the total still went up and `rate()` sees it. **A gauge
only shows the moment it was read.** Everything between two scrapes is lost.

Rules of thumb:

- Never graph a raw counter: it's a line that only climbs. Always wrap it in `rate()`.
- Never `rate()` a gauge: it means nothing.
- For things that happen a lot and quickly (requests, DB calls), count them: counters.
- For a level that changes slowly (memory, queue size, pool size), use a gauge.
- The `_max` gauges (e.g. `http_server_requests_seconds_max`) are Micrometer's partial fix:
  the slowest single request in the last ~2 minutes, so a short spike isn't completely lost.

Compare: `container_memory_working_set_bytes{namespace="url-shortener"}` worked **before**
the ServiceMonitor. That comes from the kubelet (cAdvisor), which sees the container from
the outside. JVM, HTTP and DB metrics only come from scraping the app itself.

## What I learned

- **Pull, not push.** Prometheus scrapes; the app only exposes an endpoint.
- **Scrape ≠ probe.** A probe is a yes/no for the kubelet, which acts now (restart, remove
  from traffic). A scrape collects many numbers for history, graphs and alerts.
- **The Operator pattern.** Install a CRD + controller, then describe what you want
  (ServiceMonitor) instead of editing config files.
- **Counters vs gauges.** Counters count every event, so nothing is lost between scrapes (use
  `rate()`). Gauges are a snapshot at scrape time: short events between scrapes are invisible.
- **Labels are the glue.** Release label → ServiceMonitor; Service label → Service;
  selector → pods. A missing label fails **silently**: no error, just no target.
- **Named ports pay off.** The ServiceMonitor refers to `http`, so the number can change.
- **Service labels ≠ Service selector.** `metadata.labels` describe the Service; `spec.selector` picks pods.

## Gotchas

| Symptom                                                          | Cause                                              | Fix                                                               |
|------------------------------------------------------------------|----------------------------------------------------|-------------------------------------------------------------------|
| `/actuator/prometheus` 404 in the pod                            | old image still running                            | rebuild + `kind load` + rollout restart (`redeploy-shortener.sh`) |
| No target in Prometheus                                          | Service had no labels / ServiceMonitor not applied | add label, add to `kustomization.yaml`, apply                     |
| ServiceMonitor scrapes nothing                                   | `endpoints` indented under `selector`              | `endpoints` is a sibling of `selector`, directly under `spec`     |
| Queries for `jvm_*` empty but `container_*` works                | app not scraped yet                                | ServiceMonitor                                                    |
| 4 targets DOWN (controller-manager, scheduler, etcd, kube-proxy) | on kind they only listen on localhost              | disable them in the values file (next step)                       |

## Next

- Values file: disable the 4 DOWN control-plane targets, give Prometheus storage + retention
- Grafana dashboard for the shortener
