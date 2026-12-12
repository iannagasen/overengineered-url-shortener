# Helm

Helm is the package manager for Kubernetes. A **chart** packages everything needed to run an application on Kubernetes (
Deployments, Services, permissions, custom resource definitions, config) as templates with default settings. Helm
renders the chart with your settings and applies the result to the cluster.

## When we use Helm (and when not)

- **Helm:** third-party software with many resources that someone else maintains, e.g. the monitoring stack (
  `kube-prometheus-stack`). Upgrades and rollbacks come for free.
- **Kustomize:** our own app (`infra/k8s`). Small, plain YAML we understand line by line. See [Kustomize](kustomize.md).

## Terms

| Term       | Meaning                                                            |
|------------|--------------------------------------------------------------------|
| Chart      | The package: templates + `values.yaml` defaults                    |
| Repository | Where charts are published (like a package index)                  |
| Release    | One installed instance of a chart, with a name (e.g. `monitoring`) |
| Values     | Settings that customise a chart; ours live in a values file in git |
| Revision   | Each install/upgrade of a release; used for rollback               |

## Install (WSL)

```sh
cd ~
curl -LO https://get.helm.sh/helm-v4.3.3-linux-amd64.tar.gz
curl -LO https://get.helm.sh/helm-v4.3.3-linux-amd64.tar.gz.sha256sum
sha256sum -c helm-v4.3.3-linux-amd64.tar.gz.sha256sum      # expect: OK
tar -xzf helm-v4.3.3-linux-amd64.tar.gz
mv linux-amd64/helm ~/.local/bin/helm
rm -rf linux-amd64 helm-v4.3.3-linux-amd64.tar.gz*
helm version
```

Check the [Helm releases page](https://github.com/helm/helm/releases) for newer versions.

## Commands

### Repositories

```sh
helm repo add prometheus-community https://prometheus-community.github.io/helm-charts
helm repo update                                   # refresh chart lists
helm search repo kube-prometheus-stack             # find charts and versions
```

### Inspect before installing

```sh
helm show values prometheus-community/kube-prometheus-stack > defaults.yaml   # all settings and defaults
helm template monitoring prometheus-community/kube-prometheus-stack \
  -n observability -f <values-file> > rendered.yaml                         # render to plain YAML, install nothing
```

`helm template` shows every resource a chart would create, so the chart never has to be a black box.

### Install and upgrade

```sh
helm upgrade --install <release> <repo>/<chart> \
  -n <namespace> --create-namespace \
  -f <values-file>
```

- `upgrade --install` installs the first time and upgrades afterwards, so it is safe to rerun.
- Keep every setting in the values file (in git), not in `--set` flags that get forgotten.
- Pin a chart version with `--version <x.y.z>` for reproducible installs.

### Look at what is installed

```sh
helm list -A                                  # all releases in all namespaces
helm status <release> -n <namespace>
helm get values <release> -n <namespace>      # the values you supplied
helm history <release> -n <namespace>         # revisions
```

### Roll back and remove

```sh
helm rollback <release> <revision> -n <namespace>
helm uninstall <release> -n <namespace>
```

`helm uninstall` leaves CustomResourceDefinitions (CRDs) in the cluster on purpose, because deleting them would delete
every resource of that type. Remove them manually only if needed.

## In this project

| Release      | Chart                                        | Namespace       | Values file                                             |
|--------------|----------------------------------------------|-----------------|---------------------------------------------------------|
| `monitoring` | `prometheus-community/kube-prometheus-stack` | `observability` | `infra/observability/kube-prometheus-stack-values.yaml` |

`kube-prometheus-stack` installs the Prometheus Operator, Prometheus, Grafana, Alertmanager, kube-state-metrics and
node-exporter, plus dashboards and alert rules.

Prometheus discovers apps through `ServiceMonitor` resources. By default this chart only selects ServiceMonitors
labelled `release: monitoring` (the release name).

## Common mistakes

- **Settings lost on upgrade:** values passed with `--set` on one install are not remembered by the next `helm upgrade`
  unless passed again. Use the values file.
- **Wrong namespace:** most commands need `-n <namespace>`; without it Helm looks in the current namespace.
- **Chart updates surprise you:** without `--version`, `helm upgrade` takes the latest chart from the last
  `helm repo update`.
