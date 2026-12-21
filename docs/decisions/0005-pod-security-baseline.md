# 0005: Pod security baseline

- **Status:** Accepted
- **Date:** 2026-12-22

## Context

kube-linter in CI ([0004](0004-ci-github-actions.md)) flagged all three workloads
(shortener, traffic-simulator, postgres): not set to `runAsNonRoot`, writable root filesystem.
hadolint flagged the shortener image for a non-numeric `USER`.
Pod hardening is planned for row 9 of the roadmap, but a single setting per workload is cheap now.

## Decision

Every workload gets the same baseline:

| Level | Setting | Effect |
|---|---|---|
| Pod | `runAsNonRoot: true` | the kubelet refuses to start a container whose user is root |
| Pod | `seccompProfile: RuntimeDefault` | blocks rarely needed, risky syscalls |
| Container | `readOnlyRootFilesystem: true` | an attacker can't change binaries or drop files outside the mounted volumes |
| Container | `allowPrivilegeEscalation: false` | no `setuid` route to more privileges |
| Container | `capabilities.drop: [ALL]` | none of the root-like Linux capabilities |

Per workload:

| Workload | Needs | How |
|---|---|---|
| shortener | a numeric image user; Tomcat and JVM temp files | `USER 1001:1001` in the Dockerfile; `emptyDir` on `/tmp` |
| traffic-simulator | nothing more | distroless `:nonroot` already runs as uid 65532 and the binary writes nothing |
| postgres | to never start as root; its socket directory | `runAsUser`/`runAsGroup`/`fsGroup: 999`; `emptyDir` on `/var/run/postgresql` and `/tmp` |

**Why a numeric `USER`:** the kubelet checks `runAsNonRoot` from the image's user. It can't
resolve a name like `spring` to a uid, so it would refuse to start the pod.

**Why Postgres runs as 999 from the start:** the official image starts as root and switches to
`postgres` (uid 999) itself. Starting as 999 skips that step; the entrypoint supports it as
long as the data directory is writable, which `fsGroup` takes care of.

## Verification

- All linters pass on the rendered manifests.
- Local Docker containers with the same restrictions (`--read-only`, `--cap-drop ALL`,
  `no-new-privileges`, non-root user): Postgres initialized a fresh volume and served queries;
  the shortener got through Tomcat startup with only `/tmp` writable.

## Consequences

- A new writable path (an app writing to disk) needs an `emptyDir` or a volume, or the app fails
  with "read-only file system".
- A new service starts from this baseline. Enforcing it cluster-wide (Pod Security Admission
  `restricted`, or admission policies) stays in row 9.
