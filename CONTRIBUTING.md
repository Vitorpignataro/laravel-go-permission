# Contributing

Thank you for helping improve Laravel Go Permission. The project is a Go authorization toolkit with PostgreSQL persistence and a native Laravel Go adapter. Keep changes focused and preserve explicit, fail-closed authorization semantics.

## Setup

Use the Go version declared in `go.mod`, Docker with Compose v2, and a Linux-compatible development environment (WSL is suitable). Fork or clone the repository, create a topic branch, and run:

```bash
go mod download
go mod verify
bash scripts/test.sh
```

The script starts the isolated `prbac-tests` PostgreSQL project on 127.0.0.1:55432, runs the real migrations and the complete test suite with the race detector, and generates coverage reports. Do not use a development or production database for automated tests. Remove the test environment only when no other tests are running:

```bash
docker compose -p prbac-tests -f compose.test.yaml down -v
```

For unit tests without PostgreSQL:

```bash
unset PRBAC_TEST_DATABASE_URL PRBAC_E2E_DATABASE_URL PRBAC_PREPARE_DATABASE
go test -race -count=1 ./...
```

Database tests are skipped in that mode. A green unit-only result does not establish PostgreSQL compatibility.

## Changes and testing

- Keep the authorization core independent of framework-specific APIs. Use parameterized SQL and explicit transaction ownership.
- Preserve exact name matching, default deny and error propagation. Never interpret an error as a positive authorization decision.
- Add positive, negative and operational failure tests for affected behavior; add concurrent regression tests for assignment changes where applicable.
- Maintain API compatibility where possible; document breaking changes and migration requirements.
- Run `go fmt ./...`, `go mod tidy -diff`, `go vet ./...`, and `bash scripts/test.sh` before opening a PR.
- Run the fuzz commands in the README when changing validation or policies. Keep minimized failing inputs as regression tests after fixing the underlying issue.
- Use `bash scripts/security.sh` for security changes (requires govulncheck) and `bash scripts/benchmark.sh` for performance changes. Record the environment and compare repeated measurements.
- Keep real credentials, `.env`, production data, coverage reports, raw benchmark output and secrets out of commits.

## Review and pull requests

Open a focused PR describing motivation, compatibility, security consequences and actual test results. CI must pass; review is still necessary. Dependabot updates must be reviewed for API and behavior compatibility, particularly Laravel Go and PostgreSQL adapters. Do not auto-merge dependency updates merely because CI passes.

Use [SECURITY.md](SECURITY.md) for suspected security vulnerabilities, not public issues. See [CHANGELOG.md](CHANGELOG.md) for release history. Contributions are intended to be distributed under the repository's MIT license; ensure you have the right to contribute the code.
