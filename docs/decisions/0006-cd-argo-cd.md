# 0006: CD with Argo CD (GitOps), pull-based

- **Status:** Accepted
- **Date:** 2026-12-22

## Context

CI ([0004](0004-ci-github-actions.md)) now builds, scans and pushes both images to GHCR, tagged
with the commit SHA. Deploying is still manual: `skaffold dev` or `kubectl apply` from a laptop.
The target is self-hosting on a mini PC behind Cloudflare Tunnel at our own domain, so nothing
from the internet should connect into the cluster.

## Decision

**Argo CD**, running inside the cluster, keeps the cluster equal to what Git describes (GitOps).

| Concern | Choice | Why |
|---|---|---|
| Push or pull | pull: Argo CD in the cluster reads GitHub and GHCR | no open ports, no cluster credentials in GitHub; fits a home machine behind a tunnel |
| Source of truth | the Kustomize folders in `infra/k8s`, with an overlay that uses the GHCR images | the files we already have; the Skaffold dev loop keeps using local images |
| New images | the image tag changes in Git: the `update-tags` CI job commits the new SHA into the overlay (chosen over Image Updater: no extra component, every step visible in the workflow) | Argo CD only reacts to Git; the deploy history is the Git history, rollback is `git revert` |
| Drift | auto-sync, self-heal, prune | manual changes in the cluster are undone; deleted files remove their resources |
| Secrets | by hand in stage 1, Sealed Secrets (or External Secrets) in stage 2 | plain secrets can't go in Git |
| Rollout | stage 1 on the existing kind cluster, stage 2 always-on on the mini PC with cloudflared | learn the tool on a known cluster before changing the cluster too |

## Alternatives

| Option | Why not |
|---|---|
| Flux | also GitOps and lighter, but no built-in UI; Argo CD's UI makes sync and health visible while learning |
| CI runs `kubectl apply` (push) | GitHub would need a way into the home cluster, and nothing fixes drift |
| Keep Skaffold for deploys | a dev tool: deploys whatever is on the laptop, no history, no drift correction |

## Consequences

- Roles: CI builds and tests, Argo CD deploys, Skaffold stays the inner dev loop.
- About 400 to 800 MB of RAM for Argo CD.
- Ordering between apps (Postgres before the shortener, CRDs before ServiceMonitors) needs sync waves or retries.
- Steps and progress: [Row 8 checklist](../roadmap.md#row-8-checklist-cd).
