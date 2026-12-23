---
description: Which services and variables Pump's tests need, what they skip without them, and how to run them locally. Read before adding or running a test, or deciding whether a pull request is ready.
paths: ["**/*_test.go", "bin/ci-test.sh", "docker-compose-ci-tests.yml", ".github/workflows/ci-test.yml", ".github/workflows/linter.yaml"]
---

# Testing

`README.md`, "Running The Full Test Suite", has the full steps. This file holds what is easy to get wrong.

## Services

`docker compose -f docker-compose-ci-tests.yml up -d --wait` starts the versions CI uses: Redis 5, MongoDB 4.2, PostgreSQL 15 and MySQL 8.0, on their default ports.

| Variable | Without it |
|---|---|
| `TYK_TEST_POSTGRES` | PostgreSQL tests **skip** |
| `TYK_TEST_MYSQL` | MySQL tests **skip** |
| `MONGO_DRIVER` | MongoDB tests use the old `mgo` driver, which cannot connect to MongoDB 5.1 or later |

The two `TYK_TEST_*` values are in `.github/workflows/ci-test.yml`; `bin/ci-test.sh` sets `MONGO_DRIVER`. Redis tests expect `localhost:6379`. The MongoDB address is fixed in `pumps/mgo_helper_test.go`: `localhost:27017`, database `test`, which tests drop. Never run them against a server whose data you need.

## What CI runs

`bin/ci-test.sh` runs `go vet`, the format checks, then every package. It runs `pumps` once with `MONGO_DRIVER=mgo` and once with `mongo-go`, without the race detector, and runs every package again with `GOEXPERIMENT=boringcrypto` and `-tags=boringcrypto`. It stops at the first package that fails, so later packages have not run.

The `Go Test` job in the Linter workflow runs the tests again without PostgreSQL or MySQL, so a pass there says nothing about SQL.

## With kyt

`./kyt.sh test-env up` starts Redis, MongoDB 6.0, PostgreSQL and MySQL. The `.env.test` it writes has no Pump variables:

- set `MONGO_DRIVER=mongo-go`, because its MongoDB is too new for `mgo`;
- set `TYK_TEST_POSTGRES` and `TYK_TEST_MYSQL` yourself (`--env-file` of `test-go` takes a file with them), or report the SQL tests as skipped.

`./kyt.sh tool test-go run pump` runs only the tests a change can affect.

## Which tests a change needs

- **Record or serializer:** `./analytics` and `./serializer`, with a round trip through msgpack and protobuf and an old record that still decodes.
- **SQL pumps:** PostgreSQL and MySQL. Tests on SQLite do not cover their differences.
- **Mongo pumps:** both drivers.
- **A pump that calls a service over HTTP:** an `httptest` server, as in `pumps/http_test.go`. Cover a failed request, a timeout and a cancelled context.
- **Purge loop, filters or settings:** `main_test.go`, `config_test.go` and `kv_test.go`.

Count skipped tests and say which ones did not run.
