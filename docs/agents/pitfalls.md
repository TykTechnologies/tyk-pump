---
description: CI and local setup traps in Pump. Read when a check fails for no clear reason, or when tests fail only on your machine.
paths: [".github/workflows/**", "ci/**", "bin/ci-test.sh", "go.mod", "go.sum"]
---

# Pitfalls

How to write and run tests is in [testing.md](testing.md).

## CI

- **`dep-guard / dependency-guard` goes red when `go.mod` or `go.sum` changes**, until a reviewer adds the `deps-reviewed` label. The release build, API tests and upgrade tests wait for it, and `Aggregated CI Status` is red meanwhile. Do not add the label yourself; explain each dependency change in the description. The Go tests do not wait for it.
- **A draft skips the release build and what depends on it**, and the Jira check. The Go tests and the linter do run. Read the checks again after marking it ready.
- **`Aggregated CI Status` and `Unit Tests & Linting` run on pull requests only.** They show as skipped on a merge commit. The Go tests run again on `master`, so read those jobs there.
- **`drift / drift-check`** compares the gromit files with their templates and is often red for reasons outside the pull request.
- **Lint findings do not fail the build.** golangci-lint exits with 0 and SonarCloud gets the findings. The version CI uses is in `.github/workflows/linter.yaml`; `README.md` can name an older one.
- **Visor's lenses fail when they post findings.** A red lens is review feedback, not a broken build.

## Local

- **Cached results hide a missing service.** Go does not notice that a database stopped. Always pass `-count=1`.
- **PostgreSQL tests leave tables behind.** Recreate the containers for a clean schema (`docker compose -f docker-compose-ci-tests.yml down -v`).
- **`fmt.log` and `imports.log` are leftovers** from one old commit. Nothing reads them.
- **`utils/ci-test.sh` is an unused copy of `bin/ci-test.sh`.** Only the old `.travis.yml` calls it. CI runs the one in `bin/`, so change that one.
