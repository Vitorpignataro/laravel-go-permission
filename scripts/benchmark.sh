#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."
export PRBAC_TEST_DATABASE_URL='postgres://prbac:prbac_test@127.0.0.1:55432/prbac_test?sslmode=disable'
export PRBAC_E2E_DATABASE_URL="$PRBAC_TEST_DATABASE_URL"
export PRBAC_BENCHMARK=1
unset PRBAC_PREPARE_DATABASE
docker compose -p prbac-tests -f compose.test.yaml up -d --wait
PRBAC_PREPARE_DATABASE=1 go test -count=1 ./tests/integration -run '^TestPrepareDatabase$'
# Benchmark parameters can be overridden without changing this script.
go test ./tests/integration -run '^$' \
    -bench "${PRBAC_BENCH_PATTERN:-^BenchmarkAuthorization$}" \
    -benchmem -benchtime="${PRBAC_BENCH_TIME:-2s}" \
    -cpu="${PRBAC_BENCH_CPU:-1,4,8}" -count="${PRBAC_BENCH_COUNT:-1}" \
    -timeout=45m -v | tee benchmark-results.txt
