# Authorization benchmark protocol

Use the isolated PostgreSQL database from stage 10, with no other suite, migration or application writers running. All benchmark results are pending until executed on the actual checkout.

Each dataset contains 20 roles, 103 permissions, 120 role-permission associations and one role plus one direct grant per synthetic subject. Every role has a common permission and five role-specific permissions. Each identity has a distinct ID; all receive the same direct permission. A separate known permission is never granted. Data is synthetic, created using parameterized bulk INSERTs in a single transaction, outside the measured section, and cleaned up by its unique generated prefix using foreign-key cascade. Sequence values and dead tuples may remain; use an isolated fresh database for clean comparisons. The fixture exercises subject cardinality, not arbitrary role/permission cardinality or skew. `ANALYZE` runs before measurement; no forced index selection.

| Subjects | Roles | Permissions | Role grants to subjects | Direct grants |
| ---: | ---: | ---: | ---: | ---: |
| 1,000 | 20 | 103 | 1,000 | 1,000 |
| 10,000 | 20 | 103 | 10,000 | 10,000 |
| 100,000 | 20 | 103 | 100,000 | 100,000 |

Measure `Manager.Can` for inherited allow, direct allow, and denial of an existing but ungranted permission; each runs serially and in parallel. Each call has a 2-second deadline; context setup and Go driver overhead are included. The benchmark uses a pool capped at 16 connections and a warmed dataset. `-cpu` changes GOMAXPROCS, and `RunParallel` uses that number of workers by default; serial cases remain single-caller. It measures Go-to-PostgreSQL decisions, not HTTP latency, policy lookup, TLS over a remote network, cold starts, write throughput or maximum service capacity. `ns/op` in parallel is elapsed wall time divided by operations, not individual request latency; `ops/s` is aggregate throughput, and `B/op`/`allocs/op` describe Go allocations, not PostgreSQL memory. No p95/p99 claim can be derived from these numbers.

Quick smoke test:

```bash
PRBAC_BENCH_PATTERN='^BenchmarkAuthorization$/^users_1000$/^inherited$/^serial$' \
PRBAC_BENCH_CPU=1 PRBAC_BENCH_TIME=500ms ./scripts/benchmark.sh
```

Full baseline:

```bash
./scripts/benchmark.sh
```

Repeat with `PRBAC_BENCH_COUNT=3` for comparison; record Go version, OS, CPU, RAM, PostgreSQL version, container limits, pool cap and commit SHA. Save the raw text output and compare like-for-like runs. Optional plan inspection (the EXPLAIN query mirrors the stage 6 query; compare against actual repository SQL if it has changed):

```bash
PRBAC_BENCH_EXPLAIN=1 \
PRBAC_BENCH_PATTERN='^BenchmarkAuthorization$/^users_100000$/^inherited$/^serial$' \
PRBAC_BENCH_CPU=1 PRBAC_BENCH_TIME=1s ./scripts/benchmark.sh
```

Inspect `Index Scan` / `Index Only Scan`, `Seq Scan`, estimated vs actual rows, buffers and execution time. Sequential scans on tiny tables may be optimal; do not add indexes just because one appears in a plan. The existing unique name indexes and composite primary keys are the starting point. `EXPLAIN ANALYZE` executes the statement (this one is read-only) and adds instrumentation overhead. Do not treat it as the benchmark's end-to-end timing.

Record the measured data before choosing cache or additional indexes. Set a latency/throughput target based on the consuming application's actual workload and run an HTTP load test with latency percentiles separately if needed. No performance thresholds are claimed or enforced here.
