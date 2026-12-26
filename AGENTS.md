# Tyk Pump

## What this repo is

Tyk Pump moves the analytics records the Tyk Gateway writes to Redis into permanent storage and other services. It is written in Go. It is also a library: the Gateway, Dashboard and MDCB import its record type, and MDCB runs its database pumps.

This repository is public, and so are its pull requests. Never put customer names, support tickets, internal URLs, credentials or undisclosed vulnerability details in code, tests, commits or these files.

| Path | What it holds |
|---|---|
| `main.go` | Start-up and the purge loop: read from Redis, decode, filter, write to every pump |
| `config.go`, `kv.go` | `pump.conf`, `TYK_PMP_*` environment variables, `kv://` references |
| `analytics/` | The analytics record, aggregates, GraphQL and MCP records, `analytics.proto` |
| `analytics/demo/` | Demo data generator |
| `serializer/` | msgpack and protobuf encoding of the record |
| `pumps/` | One file per backend, the `Pump` interface (`pumps/pump.go`) and the registry (`pumps/init.go`) |
| `storage/` | Redis client that reads and deletes the records |
| `retry/`, `server/`, `logger/` | HTTP retry, health endpoint, logging |
| `ci/` | Release builds, packages and smoke tests |

## How a record travels

The purge loop runs every `purge_delay` seconds. It takes records out of Redis with `GetAndDeleteSet`, so **they are gone from Redis before any pump writes them**: a pump that fails to write loses them unless it retries itself. All pumps receive the same records at the same time, each with its own timeout and filters.

## Build and run

- `go build .` builds the `tyk-pump` binary. The Go version is the one in `go.mod`.
- `make build-fips` builds with `GOEXPERIMENT=boringcrypto` and `-tags=boringcrypto`; CI runs the tests in that mode too. The released FIPS packages are built differently: [docs/agents/security.md](docs/agents/security.md#tls).
- `./tyk-pump --conf=<file>` runs it. `pump.example.conf` is a starting point. It needs Redis.

## Tests

- `go test -count=1 ./analytics ./serializer`: no services needed.
- `go test -count=1 ./pumps -run '^TestName$'`: one pump test. Many need MongoDB, PostgreSQL or MySQL.
- `./bin/ci-test.sh`: what CI runs. It needs all four databases and the variables in [docs/agents/testing.md](docs/agents/testing.md).
- `golangci-lint run ./...`: the linter, configured in `.golangci.yaml`.

**A green run can have skipped the SQL tests.** Without `TYK_TEST_POSTGRES` and `TYK_TEST_MYSQL` they skip instead of failing. Read [docs/agents/testing.md](docs/agents/testing.md) before you report that tests pass.

## Branches

Fixes land on `master` first, then go to release branches (`release-X.Y`, and `release-X.Y.Z` once frozen). Backports are cherry-picks the release bot opens from a `/release to <branch>` comment on the merged pull request. Larger work can use a shared branch, named `epic/...` or `TT-1234-...-feature-branch`, that merges into `master` when done.

Tyk engineers: put the Jira key in both the branch name and the pull request title, for example `TT-1234-short-name` and `[TT-1234] Short title`; CI checks them.

## Conventions

- **The record is a contract.** Add fields; do not rename, retype or remove them. A new field has several places to go: [docs/agents/compatibility.md](docs/agents/compatibility.md).
- **A new pump** gets its own file in `pumps/`, a line in `pumps/init.go`, embeds `CommonPumpConfig`, and returns a fresh value from `New()`. Read its environment variables with `processPumpEnvVars`. Document it in `README.md`. `AvailablePumps` in `pumps/init.go` is the full list of pump types; the comment above `PumpConfig.Type` in `config.go` feeds the docs and lacks some, so add the new name there too.
- **`WriteData` receives a context.** When the pump has a `timeout`, the caller stops waiting once it passes, but the call keeps running, so pass the context to every network call.
- **Do not change the records passed to `WriteData`.** Pumps without filters share the same slice.
- **Settings keep their names and defaults.** A renamed setting keeps the old one working, marked deprecated in its comment.
- **Never log credentials or connection strings, at any level, and never log records above debug level.** See [docs/agents/security.md](docs/agents/security.md).
- Format with `gofmt -s` and `goimports`; `bin/ci-test.sh` fails otherwise. Do not import `io/ioutil` or `github.com/pkg/errors` in new code.
- Do not edit generated files by hand: `analytics/proto/analytics.pb.go` comes from `analytics/analytics.proto`.
- Files in `.github/` and `ci/` whose header names gromit are generated in `TykTechnologies/gromit`; change them there.

## Outside this repo

- `TykTechnologies/tyk` (Gateway) writes the records with this repo's `analytics` and `serializer` packages.
- `TykTechnologies/tyk-sink` (MDCB) receives records from the `hybrid` pump over RPC and stores them with this repo's Mongo and SQL pumps.
- `TykTechnologies/tyk-analytics` (Dashboard) reads the tables and collections the pumps write.
- `TykTechnologies/storage` is the Redis, MongoDB and key-value library this repo uses. `TykTechnologies/gorm` replaces `gorm.io/gorm`.

What each relies on, and the order to merge in: [docs/agents/compatibility.md](docs/agents/compatibility.md).

## Profile

`.agents/profile.yaml` holds the facts Tyk's engineering tooling reads: Jira project, branches, linked repositories, the kyt environment for local checks, where the docs are, review lenses and how to read CI checks. `.agents/verify.yaml` says how `/verify` builds and tests Pump after merge. Both follow the schema copies in `.agents/`, taken unchanged from `schemas/` in `TykTechnologies/tyk-agentic-development` at commit `bbb9596`. Rules stay in Markdown: this file and `docs/agents/`.

## Limits

- Commit, push or open a pull request only when the user asks or the task grants write access.
- Never commit `pump.conf`, licence keys or credentials.
- Do not change `go.mod` as a side effect, and do not add a local-path `replace` to it.

## Read when

| File | Read when |
|---|---|
| [docs/agents/compatibility.md](docs/agents/compatibility.md) | Changing the analytics record, aggregates, serializers, a table or collection, the hybrid pump, an exported name in `pumps/`, or a setting |
| [docs/agents/testing.md](docs/agents/testing.md) | Adding or running a test, or deciding whether a pull request is ready |
| [docs/agents/security.md](docs/agents/security.md) | Logging anything, adding a setting that holds a secret, or changing TLS or what a record contains |
| [docs/agents/pitfalls.md](docs/agents/pitfalls.md) | A CI check fails for no clear reason, or tests fail only on your machine |
