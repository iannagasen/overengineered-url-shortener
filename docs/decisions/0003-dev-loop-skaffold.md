# 0003: Dev loop with Skaffold

- **Status:** Accepted
- **Date:** 2026-12-19

## Context

Every code change on kind meant: Gradle build, `docker build`, `kind load`, `rollout restart`,
and port-forwards for the app, Prometheus and Grafana. Slow, and easy to forget a step
(a stale image cost time more than once).

## Decision

**Skaffold**, `skaffold dev --port-forward`: build → load into kind → deploy → port-forward →
logs, repeated on every change.

| Concern | Choice | Why |
|---|---|---|
| Structure | one Skaffold config (module) per component: `postgres`, `shortener` (`requires: postgres`) | new services add a module and declare what they need |
| Build | `custom` builder → `scripts/build-shortener-image.sh` (Gradle jar + the Dockerfile) | one way to build the image, shared with Docker Compose |
| Tags | `inputDigest` | no input change → no new image → no restart |
| Manifests | each module points at its own Kustomization | plain `kubectl apply -k infra/k8s` still works |
| Platform vs apps | monitoring and the cluster via `scripts/cluster-up.sh`; namespace + Secret via a hook | `Ctrl+C` deletes what Skaffold deployed; the namespace (and the Postgres volume in it) must survive |

## Alternatives

| Option | Why not |
|---|---|
| Tilt | nicer UI, but a `Tiltfile` is code (Starlark) and local-only. Skaffold is YAML and its `build`/`render` can be reused in CI/CD |
| DevSpace | similar to Skaffold, smaller community |
| Telepresence / mirrord | run the app in the IDE connected to the cluster: good for debugging, not a build-and-deploy loop |
| Keep the script | doesn't watch, doesn't port-forward, doesn't scale to more services |

## Consequences

- Daily use: `./scripts/cluster-up.sh` once, then `skaffold dev --port-forward`.
- Guide: [docs/guides/skaffold.md](../guides/skaffold.md).
