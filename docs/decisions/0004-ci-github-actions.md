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
