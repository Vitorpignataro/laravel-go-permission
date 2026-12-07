#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."
export PRBAC_TEST_DATABASE_URL='postgres://prbac:prbac_test@127.0.0.1:55432/prbac_test?sslmode=disable'
export PRBAC_E2E_DATABASE_URL="$PRBAC_TEST_DATABASE_URL"
unset PRBAC_PREPARE_DATABASE
if ! command -v govulncheck >/dev/null 2>&1; then
    echo 'Install govulncheck: go install golang.org/x/vuln/cmd/govulncheck@latest' >&2
    exit 1
fi
go mod verify
go vet ./...
govulncheck ./...
docker compose -p prbac-tests -f compose.test.yaml up -d --wait
PRBAC_PREPARE_DATABASE=1 go test -count=1 ./tests/integration -run '^TestPrepareDatabase$'
go test -race -count=10 -v -timeout=10m ./tests/integration -run '^TestSecurity'
