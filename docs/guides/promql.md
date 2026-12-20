# PromQL

PromQL is the query language of Prometheus (and of Grafana panels on top of it).
All examples use this project's metrics and run as-is at http://localhost:9090 (Query tab).
Metric types (counter, gauge, histogram) are explained in
[the ServiceMonitor notes](../notes/prometheus-servicemonitor.md#metric-types-counter-gauge-histogram).

## The basics

**A time series** = metric name + a unique set of labels:

```
http_server_requests_seconds_count{application="shortener", method="GET", status="302", uri="/{code}"}
```

**Selectors** pick series by labels:

| Matcher | Meaning | Example |
|---|---|---|
| `=` | equals | `{status="200"}` |
| `!=` | not equal | `{uri!="/actuator/prometheus"}` |
| `=~` | regex match (whole value) | `{status=~"4..\|5.."}` |
| `!~` | regex doesn't match | `{uri!~"/actuator.*"}` |

**Two kinds of result:**

| Type | Looks like | What it is | Used for |
|---|---|---|---|
| **Instant vector** | `up` | one value per series, "now" | graphs, stats, arithmetic |
| **Range vector** | `up[5m]` | all samples per series in the last 5 min | input for functions like `rate()`, `avg_over_time()`. Can't be graphed directly |

## The functions you'll use 90% of the time

| Function | On | Does | Example |
|---|---|---|---|
| `rate(x[1m])` | counter | per-second increase, averaged over the window | requests/s |
| `increase(x[1h])` | counter | total increase in the window (`rate × seconds`) | requests in the last hour |
| `irate(x[1m])` | counter | per-second from the last 2 samples only: spiky | rarely; zoomed-in debugging |
| `sum by (label) (...)` | anything | add series up, keep only `label` | requests/s per status |
| `sum without (label) (...)` | anything | add up, drop only `label` | drop `pod`, keep the rest |
| `avg`, `max`, `min`, `count` | anything | aggregate like `sum` | `count(up{job="shortener"})` = number of pods |
| `histogram_quantile(0.95, ...)` | histogram buckets | the p95 value | latency |
| `avg_over_time(x[1h])` | gauge | average of a gauge over time | availability from `up` |
| `max_over_time(x[5m])` | gauge | peak between scrapes-ish | peak heap |
| `topk(5, ...)` | anything | the 5 biggest series | busiest endpoints |
| `absent(x)` | anything | `1` if `x` has **no** series | alert when a metric disappears |
| `x or vector(0)` | anything | `0` when `x` is empty | "no data" → 0 |

## Patterns

### RED: the three golden questions for a service

**R**ate, **E**rrors, **D**uration. If you only build three panels, build these.

```promql
# Rate: requests per second, by status
sum by (status) (rate(http_server_requests_seconds_count{application="shortener"}[5m]))

# Errors: share of 5xx responses (0.0 to 1.0)
sum(rate(http_server_requests_seconds_count{application="shortener", status=~"5.."}[5m]))
  /
sum(rate(http_server_requests_seconds_count{application="shortener"}[5m]))

# Duration: p95 latency in seconds
histogram_quantile(0.95,
  sum by (le) (rate(http_server_requests_seconds_bucket{application="shortener"}[5m])))
```

With no 5xx at all, the error query returns **nothing** (no 5xx series exist yet), not `0`.
For a panel, add `or vector(0)` after the numerator's `sum(...)`.

4xx is usually the **client's** fault (our 404 for unknown codes, 400 for bad URLs), so the
error rate that means "we're broken" is 5xx. Show 4xx separately if you care.

### Exclude noise

Probes and Prometheus's own scrapes are requests too (~0.2 req/s here, see the notes):

```promql
sum by (uri) (rate(http_server_requests_seconds_count{application="shortener", uri!~"/actuator.*"}[5m]))
```

### Average latency (cheaper than percentiles)

```promql
sum(rate(http_server_requests_seconds_sum{application="shortener"}[5m]))
  /
sum(rate(http_server_requests_seconds_count{application="shortener"}[5m]))
```

`_sum / _count` = average. Averages hide slow outliers; that's why p95/p99 exist.

### Availability

```promql
# Is the service up? (1 or 0, also 0 when there's no pod at all)
max(up{job="shortener"}) or vector(0)

# Fraction of time up over 24h, e.g. 0.998 = 99.8%
avg_over_time((max(up{job="shortener"}) or vector(0))[24h:1m])
```

`[24h:1m]` is a **subquery**: evaluate the inner expression every 1 min over 24h, giving a
range vector to `avg_over_time`. Needed because `max(...) or vector(0)` isn't a plain selector.

This returned `0.52` here: the app ran ~12.5 of the last 24 hours (Skaffold started it
that morning). The `or vector(0)` counts the time with no pod as down, which is what an SLA would do.

### Saturation (USE: utilization, saturation, errors)

For resources rather than requests:

```promql
# Memory used vs the container limit (0.0 to 1.0)
sum(container_memory_working_set_bytes{namespace="url-shortener", container="shortener"})
  /
sum(kube_pod_container_resource_limits{namespace="url-shortener", container="shortener", resource="memory"})

# CPU cores used
sum(rate(container_cpu_usage_seconds_total{namespace="url-shortener", container="shortener"}[5m]))
```

### Compare with the past

```promql
# Requests/s now vs the same time yesterday
sum(rate(http_server_requests_seconds_count{application="shortener"}[5m]))
  /
sum(rate(http_server_requests_seconds_count{application="shortener"}[5m] offset 1d))
```

### Restarts

```promql
increase(kube_pod_container_status_restarts_total{namespace="url-shortener"}[1h])
```

## Rules of thumb

- **`rate()` first, then `sum()`.** `sum(rate(x[5m]))`, never `rate(sum(x)[5m])`: `rate`
  handles counter resets per series (a pod restart sets its counter back to 0). Summing first
  hides the reset and produces a huge negative or positive spike.
- **Never graph a raw counter**, always wrap it in `rate()` or `increase()`.
- **Never `rate()` a gauge.** It's meaningless; use `avg_over_time`, `max_over_time`, `deriv`.
- **Window ≥ 4× the scrape interval.** Scrape = 15s, so `[1m]` is the minimum. `rate()` needs
  at least 2 samples in the window; smaller windows give gaps.
- **Bigger window = smoother but slower to react.** `[1m]` for live debugging, `[5m]` for
  dashboards and alerts.
- **Keep `le` in percentiles.** `histogram_quantile` needs the buckets: always `sum by (le)`
  (or `by (le, uri)` for per-endpoint p95). Dropping `le` gives nonsense.
- **Percentiles can't be averaged.** The average of each pod's p95 isn't the p95 of the service.
  Sum the buckets across pods first, then `histogram_quantile`.
- **Filter as early as possible.** Put label matchers inside the selector, not after aggregation.
- **Missing data isn't zero.** A stopped app has no series at all. Use `or vector(0)` for
  panels and `absent()` for alerts.

## Grafana specifics

| Trick | Why |
|---|---|
| `$__rate_interval` instead of `[1m]`/`[5m]` | Grafana picks a window that fits the zoom level and is always ≥ 4× the scrape interval |
| Legend: **Custom** `{{status}}` | shows `200`, `302` instead of the whole label set |
| Query type **Instant** for Stat panels | fetches only the latest value, cheaper |
| Variables: `label_values(up{job="shortener"}, pod)` | builds a dropdown; use as `pod=~"$pod"` (`=~` so "All" works) |
| **Shift+Enter** in the query box | runs the query you typed (the button may run the previous one) |
| Units (`seconds`, `bytes(IEC)`, `percent (0.0-1.0)`, `requests/sec`) | Grafana formats `0.007` as `7 ms` |
| **Explore** (left menu) | a scratchpad for queries, without building a panel |

## Debugging a query

1. **Start with the bare metric** (`http_server_requests_seconds_count`) in the Table view to see
   which labels exist.
2. **Add filters** one at a time.
3. **Add the function** (`rate`), then the **aggregation** (`sum by`).
4. **No data?** Check: is the target UP (`up{job="shortener"}`)? Is the window too small? Did a
   label name or value change (e.g. `status="200"` vs `status="2xx"`)?
5. **Discover metrics:** `{__name__=~"hikaricp.*"}` lists everything starting with `hikaricp`, or
   use the **Metrics browser** in Grafana.

## Cardinality: the one way to break Prometheus

Every unique label combination is a separate series, stored separately. A label with
unbounded values (user ID, short code, full URL, request ID) creates millions of series and
eats Prometheus's memory and disk.

- Our `uri` label is `/{code}` (the **route template**), not `/AbC1234`: Spring does that on
  purpose. Never put the short code in a label.
- Check what's biggest: `topk(10, count by (__name__) ({__name__=~".+"}))`.
- Per-entity data (clicks per link) belongs in a database or logs, not metric labels: that's
  what the analytics service is for.

## Later

- **Recording rules**: precompute expensive queries (e.g. the RED queries) as new metrics, so
  dashboards and alerts stay fast.
- **Alerting rules** (`PrometheusRule`): a PromQL expression + `for: 5m` → an alert, e.g.
  `(max(up{job="shortener"}) or vector(0)) == 0`.
