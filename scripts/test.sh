#!/usr/bin/env bash

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

cd "$ROOT_DIR"

COMPOSE=(
    docker compose
    -p prbac-tests
    -f compose.test.yaml
)

export PRBAC_TEST_DATABASE_URL="postgres://prbac:prbac_test@127.0.0.1:55432/prbac_test?sslmode=disable"

export PRBAC_E2E_DATABASE_URL="$PRBAC_TEST_DATABASE_URL"

unset PRBAC_PREPARE_DATABASE

echo ""
echo "=========================================="
echo " PRBAC - AUTOMATED TEST SUITE"
echo "=========================================="

echo ""
echo "[1/6] Starting PostgreSQL test environment"

"${COMPOSE[@]}" up -d --wait

echo ""
echo "[2/6] Preparing database migrations"

PRBAC_PREPARE_DATABASE=1 \
go test \
    -v \
    -count=1 \
    ./tests/integration \
    -run '^TestPrepareDatabase$'

echo ""
echo "[3/6] Checking Go formatting"

UNFORMATTED="$(gofmt -l .)"

if [[ -n "$UNFORMATTED" ]]; then
    echo "The following files need formatting:"
    echo "$UNFORMATTED"
    exit 1
fi

echo ""
echo "[4/6] Running static analysis and build"

go vet ./...

go build ./...

echo ""
echo "[5/6] Running full test suite"

go test \
    -race \
    -p 1 \
    -shuffle=on \
    -count=1 \
    -v \
    -skip '^TestPrepareDatabase$' \
    -covermode=atomic \
    -coverpkg=./... \
    -coverprofile=coverage.out \
    ./...

echo ""
echo "[6/6] Generating coverage reports"

go tool cover -func=coverage.out

go tool cover \
    -html=coverage.out \
    -o coverage.html

echo ""
echo "=========================================="
echo " TEST SUITE COMPLETED SUCCESSFULLY"
echo "=========================================="

echo ""
echo "Coverage report: coverage.html"

echo "The dedicated PostgreSQL container remains running."