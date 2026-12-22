# 0004: CI with GitHub Actions first, Azure Pipelines later

- **Status:** Accepted
- **Date:** 2026-12-19

## Context

Every change should be built, tested and packaged automatically. The goal is to learn
Azure Pipelines (used at work), but creating a personal Azure DevOps organization stalled
(sign-up issues, Azure billing pages asking for a credit card).

## Decision

Start with **GitHub Actions**, then port the same pipeline to **Azure Pipelines**.

| Why GitHub Actions first |
|---|
| the repo is already on GitHub: no account, no approval wait |
| free minutes for public repos |
| the concepts carry over: triggers, jobs, steps, runners, secrets, caching, artifacts |
| porting it later is a good exercise in itself: same pipeline, two systems |

## Consequences

- Pipeline: build + unit and integration tests, build the image, push it to a registry
  (GHCR), dependency and image scanning.
- Skaffold's `build`/`render` may be reused in the pipeline ([0003](0003-dev-loop-skaffold.md)).
- Azure Pipelines version once an Azure DevOps organization is available.

## How it's built (2026-12-22)

Two workflows in `.github/workflows/`:

| Workflow | Jobs | Checks |
|---|---|---|
| `ci.yml` | `detect-changes`, then `test-shortener` and `test-traffic-simulator` in parallel, each followed by `scan-and-publish-<service>-image`, then `update-tags` | Gradle `test integrationTest`; `go vet`, `go test -race`, golangci-lint, govulncheck; build, scan and push each image; write the new tags into the Argo CD overlays |
| `lint.yml` | one `lint` job | actionlint, hadolint, kubeconform, kube-linter |

| Concern | Choice | Why |
|---|---|---|
| Only test what changed | `dorny/paths-filter`; in CI a `detect-changes` job publishes job outputs, and each service job has `if:` on them | a job skipped by `if:` counts as passing for required checks; a workflow skipped by top-level `paths:` never reports and blocks the PR |
| CI: jobs per service | separate jobs | they run in parallel, need different toolchains, show their own status, and each will grow into test → image → scan |
| Lint: one job | conditional steps, `!cancelled()` | each linter takes seconds, so one VM is cheaper; `!cancelled()` runs every linter even after one fails |
| Kubernetes manifests | lint what `kubectl kustomize infra/k8s` renders | that is what gets applied; CRD schemas (ServiceMonitor) come from the datreeio CRDs-catalog |
| Tool versions | pinned in `env:` | a new upstream release can't break CI without a commit |
| Caching | `setup-gradle`; `setup-go` with `cache-dependency-path` | the JDK and checkout are fast to download; Gradle dependencies and Go modules are the slow part |
| Token | `contents: read`, `pull-requests: read` | least privilege; paths-filter reads PR files through the API |
| Path filters miss untouched files | weekly scheduled run | a green push only means the changed parts pass |
| Image scanning | Trivy on the built image, before any push; fail on fixable HIGH/CRITICAL | an image that fails never reaches the registry. Unfixed CVEs are skipped: there is nothing to act on |
| Scan output | two Trivy runs: SARIF uploaded to the Security page (never fails), then a table in the log (the gate) | Trivy writes one format per run; uploading first keeps the Security page current even when the gate fails |
| Deploy trigger | `update-tags` runs `kustomize edit set image` in `infra/k8s/overlays/local/<service>` for each image pushed in this run, commits as `github-actions[bot]` and pushes; only this job has `contents: write`, one run at a time (`concurrency`) | Argo CD deploys whatever Git says, so a new image only deploys once its tag is in Git ([0006](0006-cd-argo-cd.md)). Pushes made with `GITHUB_TOKEN` start no workflows, so the bot commit can't loop |
| Image tags | the commit SHA, never `latest` | a running pod points at exactly one commit; `latest` changes under you and can't be rolled back to |
| Pushing | only on `push` to `main`, after the scan; `packages: write` only on the image jobs | unreviewed PR code never reaches the registry; test steps never hold a token that can publish |
| Build cache | `type=gha` with one `scope` per image | with the default shared scope, each image's cache overwrites the other's |
| Base image lags behind fixes | `apt-get upgrade` in the shortener's runtime stage; delete `/usr/bin/pebble` (an unused Go binary in the base image) | `eclipse-temurin` images are rebuilt less often than Ubuntu ships fixes. Trade-off: two builds of one commit can differ slightly |

Still to do: see the [Row 4 checklist](../roadmap.md#row-4-checklist-ci).
Guide: [docs/guides/github-actions.md](../guides/github-actions.md).
