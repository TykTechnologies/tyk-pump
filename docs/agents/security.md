---
description: What sensitive data passes through Pump and how to handle it in logs, settings and outputs. Read before logging anything, adding a setting that holds a secret, or changing TLS or what a record contains.
paths: ["analytics/**", "serializer/**", "pumps/**", "main.go", "config.go", "kv.go", "storage/**", "retry/**", "logger/**"]
---

# Security

## Records hold personal data and secrets

A record can carry the API key, the IP address and the full request and response (`APIKey`, `IPAddress`, `RawRequest`, `RawResponse`). Operators limit what a backend receives with `omit_detailed_recording`, `ignore_fields`, `max_record_size` and filters. `filterData` in `main.go` applies these before `WriteData`.

- A pump sends only the records it is given. Do not fetch or rebuild a field that was removed.
- A new record field that can hold user data must work with `ignore_fields` (`RemoveIgnoredFields` in `analytics/analytics.go`).
- Do not log a record, or part of its request or response, above debug level.

## Secrets in settings

- Do not log a whole configuration struct. Log named fields that hold no secret.
- Mask connection strings: `retry.RedactURL` for an HTTP address, `GetBlurredURL` for MongoDB. `GetBlurredURL` can return an address unchanged when the password is shorter than three characters or there is no `user:password` pair, so do not rely on it for those. `TestHTTPPump_URLCredentialsAreNotLogged` shows how to test it.
- Settings can refer to a secret store with a `kv://` reference. A pump that reads its variables with `processPumpEnvVars` supports this. Deprecated `PMP_*` variables do not, and Pump stops at start-up when one holds a reference: keep that.

## TLS

Use `NewTLSConfig` in `pumps/common.go` for a new pump. Certificate checks stay on by default; `ssl_insecure_skip_verify` is the operator's choice.

There are two FIPS builds. The released packages are built with the `fips` tag and `GOFIPS140` (`ci/goreleaser/goreleaser.yml`). `make build-fips` and CI's second test pass use the `boringcrypto` tag instead, the only one that compiles `pumps/fips.go`. Check a TLS change against both.
