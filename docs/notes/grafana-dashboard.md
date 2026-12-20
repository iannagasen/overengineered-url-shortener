# Creating a Grafana dashboard for the shortener

How to build a dashboard from the Prometheus queries in
[the ServiceMonitor notes](prometheus-servicemonitor.md), then keep it in git.
Query patterns and tips: [PromQL guide](../guides/promql.md).

## Open Grafana

With `skaffold dev --port-forward` running: http://localhost:3001, user `admin`
(the local port is `localPort` in `skaffold.yaml`).

```sh
kubectl get secret -n observability monitoring-grafana -o jsonpath='{.data.admin-password}' | base64 -d; echo
```

> If the password is rejected: Grafana stores it only when it first creates its database.
> A later `helm upgrade` can put a new password in the Secret without restarting Grafana.
> Fix: `kubectl rollout restart deployment/monitoring-grafana -n observability`.

## Words you need

| Term            | Meaning                                                                          |
|-----------------|----------------------------------------------------------------------------------|
| **Data source** | where data comes from. The chart already added **Prometheus** (uid `prometheus`) |
| **Dashboard**   | a page of panels, with one time range for all of them                            |
| **Panel**       | one box: a query + a visualization (time series, stat, gauge, table...)          |
| **Query**       | PromQL, the same as in the Prometheus UI                                         |
| **Variable**    | a dropdown at the top (e.g. pod) that queries can use as `$pod`                  |
| **Row**         | a collapsible group of panels                                                    |

## Look at the built-in dashboards first

The chart ships ~25 dashboards. **Dashboards** in the menu, then e.g.:

- **Kubernetes / Compute Resources / Namespace (Pods)**: pick namespace `url-shortener`,
  see CPU and memory of the shortener and Postgres
- **Kubernetes / Compute Resources / Multi-Cluster**: CPU and memory of the whole cluster
- **Node Exporter / Nodes**: the kind node itself

They're read-only (provisioned from ConfigMaps). Good examples of how panels are built:
open a panel's menu → **Edit** to see its query.

![Built-in dashboard: Compute Resources / Multi-Cluster](../images/grafana-builtin-compute-multi-cluster.png)

## Build the shortener dashboard

**Dashboards → New → New dashboard**. Grafana 13 has a new editor (most tutorials show the old one):

- Add a panel with the **blue `+` in the right-hand toolbar** → click the **Panel** box. The `+` at the
  top left only adds variables, filters, annotations and links.
- In the panel editor, the visualization is changed with **Change** next to its name (top right).
- If the right-hand toolbar is hidden, expand it with the `|←` button at the bottom right.

For each panel: paste the query (switch the query editor from **Builder** to **Code**),
pick the visualization on the right, set title and unit, then **Back to dashboard**.
Run the query with **Shift+Enter** in the query box: the *Run queries* button can run the
previously committed text instead of what you just typed.

| Panel                   | Query                                                                                                                                                                         | Visualization | Unit / options                                 |
|-------------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|---------------|------------------------------------------------|
| Up                      | `max(up{job="shortener"}) or vector(0)`                                                                                                                                       | Stat          | value mappings: 1 = UP (green), 0 = DOWN (red) |
| Pods status             | `up{job="shortener"}`, legend `{{pod}}`, query type **Instant**                                                                                                               | Stat          | same mappings, text mode *Value and name*      |
| Requests/s by status    | `sum by (status) (rate(http_server_requests_seconds_count{application="shortener"}[1m]))`                                                                                     | Time series   | unit `requests/sec`, legend `{{status}}`       |
| p95 latency             | `histogram_quantile(0.95, sum by (le) (rate(http_server_requests_seconds_bucket{application="shortener"}[5m])))`                                                              | Time series   | unit `seconds`                                 |
| Error rate (4xx/5xx)    | `sum(rate(http_server_requests_seconds_count{application="shortener", status=~"4..\|5.."}[5m])) / sum(rate(http_server_requests_seconds_count{application="shortener"}[5m]))` | Time series   | unit `percent (0.0-1.0)`                       |
| JVM heap                | `sum by (id) (jvm_memory_used_bytes{application="shortener", area="heap"})`                                                                                                   | Time series   | unit `bytes(IEC)`, legend `{{id}}`             |
| DB connection borrows/s | `rate(hikaricp_connections_usage_seconds_count{application="shortener"}[1m])`                                                                                                 | Time series   | unit `ops/sec`                                 |

Why these two "up" panels:

- **Up**: `max()` merges all pods into one value, "is the *service* up?". With 2 pods and 1
  down it stays UP, correctly. `or vector(0)` turns "no pod at all" (no series, so *No data*)
  into `0` = DOWN.
- **Pods status**: no `max()`, so one tile per pod. Query type **Instant** matters: with Range,
  Stat shows the last value of every pod that existed in the time range, so pods that are
  long gone (every Skaffold restart creates a new name) show as UP.
- A **State timeline** with the same per-pod query (type Range) shows *when* each pod was down.
- To see a pod that is permanently DOWN: `skaffold dev --port-forward -p broken-pod --status-check=false`.

Tips:

- **Legend**: under the query, *Options → Legend* → Custom: `{{status}}` shows `200`, `302`... instead of the whole
  label set.
- **Unit**: right panel, *Standard options → Unit*. Grafana then shows `7 ms` instead of `0.007`.
- **Thresholds**: on the Up and error-rate panels, red above a limit makes problems visible at a glance.
- Run `./scripts/generate-traffic.sh 120` so the graphs have something to show.

**Save** (top right), name it `Shortener`.

> 📸 _Screenshot: the finished Shortener dashboard_

## Add a pod variable

Useful once there's more than one replica.

**Edit → Settings → Variables → New variable**:

| Field                    | Value                                    |
|--------------------------|------------------------------------------|
| Type                     | Query                                    |
| Name                     | `pod`                                    |
| Query                    | `label_values(up{job="shortener"}, pod)` |
| Multi-value, Include All | on                                       |

Then add `pod=~"$pod"` to each query, e.g.
`jvm_memory_used_bytes{application="shortener", area="heap", pod=~"$pod"}`.

> 📸 _Screenshot: the pod dropdown_

## Keep it in git (dashboards as code)

**Problem:** Grafana has no persistent storage here (`persistence.enabled: false`). A
dashboard made in the UI lives in Grafana's database, in an `emptyDir`: a Grafana restart
deletes it. And it isn't reviewable or reproducible.

**Fix:** export it as JSON and ship it as a ConfigMap. The chart runs a **sidecar** next to
Grafana that watches all namespaces for ConfigMaps labeled `grafana_dashboard: "1"` and
loads them. That's how the ~25 built-in dashboards get there too.

1. Export the JSON. In Grafana 13 it's not in the share menu:
   - UI: **Edit** → right-hand toolbar **`{ }`** (JSON Model) → **Copy to clipboard**. Or
   - API (classic format, no clicking):

     ```sh
     P=$(kubectl get secret -n observability monitoring-grafana -o jsonpath='{.data.admin-password}' | base64 -d)
     curl -s -u "admin:$P" http://localhost:3001/api/dashboards/uid/adjqsx6 \
       | python3 -c 'import json,sys; d=json.load(sys.stdin)["dashboard"]; d["id"]=None; d.pop("version",None); print(json.dumps(d, indent=2))'
     ```

   Keep the `uid`: it keeps the URL (`/d/adjqsx6/...`) stable across rebuilds.
2. Put it next to the app's manifests: `infra/k8s/shortener/dashboards/shortener.json`.
3. Let Kustomize turn it into a ConfigMap, in `infra/k8s/shortener/kustomization.yaml`:

   ```yaml
   configMapGenerator:
     - name: shortener-dashboard
       files:
         - dashboards/shortener.json
       options:
         labels:
           grafana_dashboard: "1"
         disableNameSuffixHash: true
   ```

4. Skaffold redeploys it (or `kubectl apply -k infra/k8s`). The sidecar picks it up within
   about a minute, no Grafana restart.
5. Check: `kubectl get cm -n url-shortener -l grafana_dashboard=1`, then find `Shortener` under Dashboards.

Because the ConfigMap is part of the shortener's manifests, it comes and goes with the app:
`Ctrl+C` on `skaffold dev` removes the dashboard too. That's intended: no app, no app dashboard.

**Formats.** The file must be **JSON**: the sidecar copies every key of the ConfigMap into the
Grafana pod, but Grafana's file provisioning only loads `*.json` files. Tested on Grafana 13:

| File | Loaded? |
|---|---|
| classic dashboard JSON (`title`, `panels`, `schemaVersion`) | ✅ |
| v2 resource as JSON (`apiVersion: dashboard.grafana.app/v2`, `spec.elements`, `spec.layout`) | ✅ (ours) |
| v2 resource as **YAML** | ❌ copied into the pod, ignored |

The v2 format *looks* like a Kubernetes object because Grafana 12+ runs a Kubernetes-style API
inside Grafana. It isn't a resource in our cluster (no `dashboard.grafana.app` API), so it can't
be `kubectl apply`'d; it only travels inside the ConfigMap.

Provisioned dashboards can't be saved from the UI. To change one: edit in the UI, export
again, replace the JSON, commit. Same flow as the ServiceMonitor: **the app team owns its
dashboard, next to its code**, and the platform loads it.

**Check it survives:** `kubectl rollout restart deployment/monitoring-grafana -n observability`
wipes Grafana's database; the dashboard comes back from the ConfigMap. The API confirms it:
`/api/dashboards/uid/adjqsx6` → `meta.provisioned: true`, `provisionedExternalId: shortener.json`.

> 📸 _Screenshot: the dashboard loaded from the ConfigMap (provisioned)_

## What I learned

- **A healthy `up` graph is boring.** Pick the visualization for the question: Stat for "now",
  State timeline for "when", Time series for values that change.
- **Service vs pods.** `max(up)` answers "is the service up?", per-pod `up` answers "which pod?".
  Replicas exist so that one bad pod doesn't make the service DOWN.
- **Missing data isn't 0.** No pod = no series; `or vector(0)` makes it visible.
- **Instant vs Range.** Range-based Stat panels show stale series (old pod names).
- **UI state is lost state.** Grafana here has no persistent storage. Anything not in git is
  temporary: dashboards as code via a labeled ConfigMap, like the ServiceMonitor via a label.
- **Grafana only loads `.json` dashboards**, classic or v2; not YAML.
- **Grafana 13's editor differs from most tutorials**: add panels from the right-hand toolbar,
  export via the JSON model or the API.
- **Skaffold waits for every Deployment** to be ready: an intentionally broken pod needs
  `--status-check=false`, and port-forwarding only starts after the deploy finishes.

## Next

- Alerts from the same queries: `PrometheusRule` (e.g. `up{job="shortener"} == 0`)
- Persist Grafana or make the admin password fixed (`grafana.admin.existingSecret`)
