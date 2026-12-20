# Skaffold

[Skaffold](https://skaffold.dev) automates the inner dev loop on Kubernetes:
**build → load image into kind → deploy → port-forward → stream logs**, and again on every
code change. It replaces the manual build, `kind load`, `rollout restart` and port-forwards.

## Install

```sh
curl -Lo ~/.local/bin/skaffold https://storage.googleapis.com/skaffold/releases/latest/skaffold-linux-amd64
chmod +x ~/.local/bin/skaffold
skaffold version
```

## Commands

| Command | Does |
|---|---|
| `skaffold dev --port-forward` | the loop: watch, rebuild, redeploy, forward ports, show logs. `Ctrl+C` removes what it deployed |
| `skaffold run` | build + deploy once, keep it running (no watch, no cleanup) |
| `skaffold delete` | remove what `skaffold run` deployed |
| `skaffold render` | print the final manifests (image tags filled in), deploy nothing |
| `skaffold build` | only build the images |
| `skaffold dev -m shortener` | only that module (+ what it `requires`) |
| `skaffold dev --port-forward -p broken-pod --status-check=false` | with a **profile**: adds a permanently DOWN shortener pod (`infra/k8s/experiments/`) to test monitoring. The flag stops Skaffold from waiting for a pod that is never ready. `Ctrl+C` removes it too |

## How it's set up

```
scripts/cluster-up.sh      once per cluster: kind + monitoring (Helm)     ← platform
skaffold.yaml              the dev loop: postgres + shortener modules     ← apps
  ├─ postgres   hook: namespace + Secret from .env, then infra/k8s/postgres
  └─ shortener  requires postgres; builds the image, then infra/k8s/shortener
```

**Modules.** `skaffold.yaml` holds one config per component (`metadata.name`). A config can
`require` others, so a new service (gateway, analytics...) gets its own module and
depends on what it needs. Each module points at its own Kustomization folder; the root
`infra/k8s/kustomization.yaml` still composes everything for plain `kubectl apply -k infra/k8s`.

**Build.** A `custom` builder runs `scripts/build-shortener-image.sh` (Gradle jar, then the
same Dockerfile as Docker Compose), so there is one way to build the image. Skaffold passes
the tag in `$IMAGE`. On a kind cluster it loads the image into the node itself (no registry).

**Image tags.** `tagPolicy: inputDigest` tags the image with a hash of its inputs
(`dependencies.paths`). The manifests say `image: shortener:dev`; Skaffold swaps in the real
tag at deploy time. No change in inputs → same tag → no restart. Test files aren't inputs,
so editing a test doesn't rebuild.

**What's not in the loop, and why.**

| Thing | Where instead | Why |
|---|---|---|
| Monitoring stack | `cluster-up.sh` (Helm) | a cluster add-on, installed once; reinstalling it on every `dev` would be slow, and `Ctrl+C` would uninstall it. Later: Argo CD |
| Namespace + Secret | hook `scripts/create-dev-secret.sh` | `Ctrl+C` deletes what Skaffold deployed. Deleting the namespace would delete the Postgres volume; the Secret comes from `.env`, which isn't in git |

On `Ctrl+C`, the Postgres StatefulSet is deleted but its PVC isn't, so data survives to the
next `skaffold dev`.

## Gotchas

- The ServiceMonitor needs the monitoring CRDs: run `cluster-up.sh` before the first `skaffold dev`.
- Port already in use (an old `kubectl port-forward` still running): stop it, or Skaffold picks another port and prints it.
- `skaffold dev` exits right away with a status-check error: see the pod with `kubectl get pods -n url-shortener` / `kubectl events -n url-shortener`. The deadline is 180s.
