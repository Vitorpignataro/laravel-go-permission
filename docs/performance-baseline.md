# Local performance baseline — pre-v0.1.0

These are developer-reported measurements from stage 11, not CI measurements or production capacity guarantees. Raw output included a passing benchmark run (145.536 s total) and a separate EXPLAIN run. The exact commit, RAM allocation, PostgreSQL configuration, actual server version and Go patch version were not supplied with the output; record them in future runs.

- CPU: Intel Core 7 240H; Linux AMD64.
- PostgreSQL 18 Docker image according to the stage 10 Compose configuration.
- Configured benchmark pool: up to 16 connections; no application-level decision cache.
- Fixture design: 20 roles, 103 permissions; one role and one direct permission per subject.
- Measurements: `Manager.Can` against real PostgreSQL, including Go-side work and database communication.

## Parallel throughput (GOMAXPROCS=8)

| Subjects | Inherited allow | Direct allow | Denied |
|---:|---:|---:|---:|
| 1,000 | 13,631 ops/s | 17,932 ops/s | 14,117 ops/s |
| 10,000 | 14,650 ops/s | 18,390 ops/s | 14,686 ops/s |
| 100,000 | 14,020 ops/s | 16,623 ops/s | 12,815 ops/s |

## Serial mean elapsed time (GOMAXPROCS=1)

| Subjects | Inherited allow | Direct allow | Denied |
|---:|---:|---:|---:|
| 1,000 | 0.251381 ms | 0.200929 ms | 0.279387 ms |
| 10,000 | 0.277088 ms | 0.208188 ms | 0.259176 ms |
| 100,000 | 0.256631 ms | 0.213646 ms | 0.319402 ms |

All reported scenarios had 33 Go allocations per operation and approximately 1,975–1,980 B/op. Parallel ns/op is amortized elapsed time, not individual request latency.

The separate inherited check EXPLAIN at 100,000 subjects reported 0.218 ms planning, 0.115 ms execution and 15 shared buffer hits. The plan used the unique permission-name index and both subject assignment primary-key indexes; a sequential scan covered only 120 role-permission rows. This does not establish performance at larger role-permission cardinalities.

## Reproduce and compare

```bash
bash scripts/benchmark.sh
PRBAC_BENCH_COUNT=5 bash scripts/benchmark.sh
```

Record `git rev-parse HEAD`, `go version`, actual PostgreSQL version, machine/container CPU and memory settings, and the raw results. Compare repeated runs under equivalent conditions. See [the benchmark protocol](benchmark.md).

The baseline does not measure p95/p99, saturation, HTTP traffic, remote database latency, contextual policy cost, many roles per identity, or sustained mixed read/write workloads. No cache or index changes are justified solely by these measurements.
