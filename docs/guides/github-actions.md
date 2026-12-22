# GitHub Actions

How the workflows in `.github/workflows/` work, and the concepts behind them.
Decision and reasons: [0004](../decisions/0004-ci-github-actions.md).

## Building blocks

```
workflow (a file in .github/workflows/)
  └─ triggered by events (on: push, pull_request, schedule, workflow_dispatch)
       └─ jobs: each on its own fresh VM, in parallel unless `needs:` orders them
            └─ steps: run in order on that VM, sharing its files
                 ├─ run:  a shell command
                 └─ uses: an action (someone's packaged script, e.g. actions/checkout@v7)
```

- **One push can start several runs:** every workflow whose trigger matches gets its own run.
  Run numbers (`#1`, `#2`) count per workflow.
- **Every job starts from nothing:** a fresh VM, so checkout, toolchains and dependencies are
  downloaded each time. Caching is what makes that fast.

## Our workflows

| File | Jobs | Runs |
|---|---|---|
| `ci.yml` | `detect-changes` → `test-<service>` → `scan-and-publish-<service>-image` → `update-tags` | tests, image and deploy tag for the service that changed |
| `lint.yml` | `lint` | actionlint, hadolint, kubeconform, kube-linter for the area that changed |

Both run on push to `main`, pull requests, a weekly schedule, and by hand.

**Run by hand:** Actions tab → pick the workflow on the left → **Run workflow** (top right of the
runs list). Needs `workflow_dispatch:` in the file, on the default branch. **Re-run all jobs** on
a run page is different: it repeats the same event, with the same diff.

## Steps and jobs: which one?

| Use separate jobs when | Use steps in one job when |
|---|---|
| the work is long and can run in parallel | each piece takes seconds (a VM takes 10-20 s to start) |
| it needs its own status or re-run | it shares files with the steps before it |
| it needs a different toolchain | |

That is why CI has a job per service and lint has one job.

## Outputs

A step writes `name=value` lines to the file in `$GITHUB_OUTPUT`; the runner turns them into
outputs.

| Read from | Expression |
|---|---|
| a step in the same job | `steps.<step id>.outputs.<name>` |
| another job | `needs.<job id>.outputs.<name>`, after that job lists it under `outputs:` |

```yaml
jobs:
  detect-changes:
    outputs:
      shortener: ${{ steps.filter.outputs.shortener }}   # publish a step output as a job output
    steps:
      - id: filter
        uses: dorny/paths-filter@v4
        ...
  test-shortener:
    needs: detect-changes                                 # wait, and gain access to its outputs
    if: ${{ needs.detect-changes.outputs.shortener == 'true' }}
```

A job's `if:` is evaluated before its VM starts, so it can't read its own steps. That is why
CI needs a separate `detect-changes` job and lint doesn't.

## Running only what changed

| Method | Decides | Catch |
|---|---|---|
| `paths:` under `on:` | whether the whole workflow runs | a skipped workflow never reports: a required check waits forever |
| `paths-filter` + `if:` | per job or per step | one extra action; a job skipped by `if:` counts as passing |

`paths-filter` compares a pull request with its base branch, and a push with the previous commit.
A manual or scheduled run has no diff, so the conditions need to treat it as "run everything".

**A green run only covers what changed.** Untouched files aren't checked; the weekly scheduled
run and **Run workflow** check everything.

## Conditions on steps

If a step's `if:` uses none of the status functions, GitHub adds `success() &&` in front: one
failed step skips all later ones.

| Function | True when |
|---|---|
| `success()` | no earlier step failed (the hidden default) |
| `failure()` | an earlier step failed |
| `cancelled()` | the run was cancelled (Cancel button, `concurrency`) |
| `always()` | always, even after a cancel |

`if: ${{ !cancelled() && ... }}` runs a step even after an earlier failure, but not after a
cancel. Lint uses it so every linter reports in one run. The job still fails if any step failed.

## Caching

| Downloaded each run | Cache it? |
|---|---|
| checkout (`fetch-depth: 1`: only the triggering commit) | no, it's seconds |
| JDK (`setup-java`) | no, restoring a cache would be the same download |
| Gradle distribution and dependencies | yes: `gradle/actions/setup-gradle` |
| Go modules | yes: `setup-go`, with `cache-dependency-path` because `go.sum` isn't at the repo root |

`setup-java`'s `cache: gradle` also works, but restores all or nothing and never cleans up.
Don't combine it with `setup-gradle`.

## Permissions

`permissions:` limits the `GITHUB_TOKEN` the workflow gets. Start from `contents: read` and add
only what a job needs (`pull-requests: read` for paths-filter, later `packages: write` to push
images).

## Gotchas

- **YAML indentation:** `steps:` one level too far left becomes a job called `steps`. actionlint
  catches it.
- **Quote versions:** `java-version: '26'`. Unquoted, YAML reads numbers, and `21.10` becomes `21.1`.
- **Action tags:** `@v6` must exist as a tag. Some projects only publish full tags such as `v10.0.0`.
- **Case matters on the runner:** Linux is case-sensitive (`./actionLint` is not `./actionlint`).
- **Run the linters locally first:** the commands are in `lint.yml`; the tools are single binaries.
