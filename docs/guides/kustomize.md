# Kustomize

Kustomize builds the final Kubernetes YAML from our manifests before sending it to the cluster. It is built into
`kubectl` (`-k`), so there is nothing to install.

## Plain kubectl vs Kustomize

|                 | Plain kubectl                                   | Kustomize                                                        |
|-----------------|-------------------------------------------------|------------------------------------------------------------------|
| Command         | `kubectl apply -R -f infra/k8s`                 | `kubectl apply -k infra/k8s`                                     |
| What is applied | Every YAML file in the folder, unchanged        | Only files listed in `kustomization.yaml`, after transformations |
| Namespace       | Written in every file, or `-n` on every command | Set once, stamped on every resource                              |
| Environments    | Copy all files per environment                  | Shared `base/` + small `overlays/`                               |

Kustomize does not use templates: every manifest stays valid YAML that works on its own. Kustomize layers changes on
top.

## Our setup

```
infra/k8s/
├── kustomization.yaml        # entry point: what to include and how to transform it
├── namespace.yaml
├── postgres/
│   ├── statefulset.yaml
│   └── service.yaml
└── shortener/
    ├── deployment.yaml
    └── service.yaml
```

```yaml
apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
namespace: url-shortener      # added to every resource

resources: # only these files are built and applied
  - namespace.yaml
  - postgres/service.yaml
  - postgres/statefulset.yaml
  - shortener/deployment.yaml
  - shortener/service.yaml
```

None of the manifests contain a `namespace:` field; Kustomize adds it when building.

## Commands

```sh
kubectl kustomize infra/k8s      # build and print the final YAML (changes nothing)
kubectl diff -k infra/k8s        # show what apply would change in the cluster
kubectl apply -k infra/k8s       # build and apply
```

Run `kubectl kustomize` before applying: once generators and patches are used, its output is the only place the final
YAML is visible.

## Features

| Feature                                  | What it does                                                                      | Used here             |
|------------------------------------------|-----------------------------------------------------------------------------------|-----------------------|
| `resources`                              | Lists the files (or folders) to include                                           | Yes                   |
| `namespace`                              | Sets the namespace on every resource                                              | Yes                   |
| `labels`                                 | Adds labels to every resource                                                     | Not yet               |
| `images`                                 | Changes image names/tags without editing the Deployment                           | Not yet (CI, Argo CD) |
| `configMapGenerator` / `secretGenerator` | Builds ConfigMaps/Secrets from files or literals, with a content hash in the name | Not yet               |
| `patches`                                | Changes specific fields (e.g. `replicas`) without copying the whole file          | Not yet (overlays)    |
| Overlays                                 | `base/` for what every environment shares, `overlays/<env>/` for the differences  | Not yet               |

### Generators and the hash suffix

A generated ConfigMap gets a name like `shortener-config-7h2k9m4t`. The suffix is a hash of its content, and Kustomize
rewrites every reference to it. Changing a value changes the name, so the Deployment changes and Kubernetes restarts the
pods with the new values. A plain ConfigMap does not do this: pods keep the old environment values until restarted.

### Overlays (planned)

```
infra/k8s/
├── base/                     # shared: shortener Deployment + Service
└── overlays/
    ├── local/                # kind: in-cluster Postgres, 1 replica
    └── eks/                  # AWS: RDS URL, more replicas, CI image tag
```

An overlay's `kustomization.yaml` points at `../../base` and adds only its differences. Apply one environment with
`kubectl apply -k infra/k8s/overlays/local`.

## Common mistakes

- **File not deployed:** it is in the folder but not listed in `resources`.
- **Secret not found:** the Secret is created outside Kustomize (`kubectl create secret`), so it needs
  `-n url-shortener` explicitly.
- **`kubectl delete -k infra/k8s` deletes the namespace too**, and everything in it, because `namespace.yaml` is in
  `resources`. To remove only some resources, delete them by name.
- **Editing a file without applying:** `kubectl diff -k infra/k8s` shows whether the cluster matches the files.

## Kustomize vs Helm

|          | Kustomize                            | Helm                                                                 |
|----------|--------------------------------------|----------------------------------------------------------------------|
| Files    | Plain YAML + patches                 | Templates (`{{ .Values.x }}`) + `values.yaml`                        |
| Strength | Simple, readable, built into kubectl | Packaging and distributing software                                  |
| Use for  | Our own app                          | Installing third-party software (Prometheus, Argo CD, CloudNativePG) |

Argo CD supports both.
