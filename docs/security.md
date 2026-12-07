# Security model and operational boundaries

Status: pre-release, stage 11 review and local validation pending. This is a design-level review of the implemented contracts, not an independent audit of the complete checkout or a certification.

## Trust boundaries

The consuming application authenticates the user, supplies a trusted canonical subject ID, authorizes administrative mutations, and loads trusted resource attributes. The library checks global permissions, combines explicitly provided resource conditions, and persists RBAC data. The PostgreSQL primary is the source of truth. A caller-provided Manager is a privileged API, not an authenticated management endpoint. Do not expose it directly to untrusted clients.

| Threat | Existing design / required control | Validation or residual risk |
| --- | --- | --- |
| SQL injection | Parameterized values and fixed internal table/column names | Literal quotes and SQL-looking text regression test; not an exhaustive audit |
| Identity spoofing | Use authenticated context, never arbitrary headers or body IDs | Stage 10 guest/header test; application owns identity resolution |
| Implicit privilege escalation | Exact permission checks; no admin or wildcard override | Stage 11 literal/wildcard tests; protect management APIs |
| IDOR / broken object authorization | Explicit RBAC AND resource condition | Stage 9/10 policy tests; app must apply policy on every relevant path |
| Stale authorization | Read primary; no cache | Subsequent checks see committed grants/revocations in READ COMMITTED, not a guarantee for already-running requests |
| Partial synchronization | Atomic writes and transaction-level advisory locks | Stage 11 concurrent reader observes only committed complete sets |
| Concurrent grant/revoke | Same subject-scoped write lock | Last committed operation determines state; no promise of arrival-order fairness |
| Transaction failure | Rollback/savepoints; caller owns transaction | Test uncommitted visibility, lock timeout and subsequent recovery |
| Deadlock / lock exhaustion | Deterministic acquisition where possible, bounded contexts | Multiple operations in caller-owned transactions can still deadlock; retry entire aborted transaction when safe |
| Tenant confusion / ID reuse | Single identity namespace; stable non-reused IDs | Multi-tenancy not implemented; clear assignments as part of identity lifecycle |
| Denial of service | Input limits, caller timeouts, bounded pool | Bound bulk assignment sizes, request rates and concurrent admin operations in application |
| Dependency vulnerabilities | govulncheck and module integrity verification | Scan actual dependencies; not proof of absence of unknown vulnerabilities |

## Concurrency contract

Assignment operations serialize cooperating writers by subject or role using PostgreSQL transaction-scoped advisory locks. A caller-owned READ COMMITTED transaction retains those locks until commit or rollback; do not use one transaction concurrently. Locks are not taken by plain authorization reads. Reads see the statement snapshot and may legitimately see the old committed assignment while a writer is in flight. A successful revocation does not cancel decisions already obtained. Direct external SQL writers do not automatically obey the advisory lock protocol. The 64-bit lock hash can collide, causing additional contention rather than identity equivalence. No lock-free or deadlock-free guarantee is made.

PostgreSQL may abort a deadlocked transaction (SQLSTATE 40P01), or a serializable transaction may fail (40001). If the application retries, retry the complete transaction with bounded attempts and backoff only where its effects are safe to repeat. A failed savepoint recovery requires rollback of the outer transaction. Use context deadlines and avoid external network calls while holding database locks.

## Identity and resource safety

Do not reuse a numeric subject ID across namespaces or tenants. Clear assignments before reuse/deletion as appropriate; coordinate with the identity lifecycle to prevent concurrent re-grants. Use deterministic PostgreSQL collations for exact name/ID matching. Do not assume a global permission proves record ownership. Load resource data server-side; use row locks or conditional writes for mutable resource conditions. Separate RBAC and policy reads are not an atomic snapshot of all business state. Never treat an error as allow. Do not cache a decision beyond its documented freshness boundary.

## Operations

Use a primary database with TLS and least privilege in production; migrations can run under a separate privileged account. Set pool size according to database connection budget and replica count, and set request/operation deadlines. Keep permissions administrative endpoints authenticated, authorized, audited and rate limited. Application-defined callbacks must be trusted code; the library does not sandbox them. Do not leak raw database errors or secrets to HTTP clients. Audit events and cache invalidation are not provided by this release.

## Dependency checks

```bash
go install golang.org/x/vuln/cmd/govulncheck@latest
export PATH="$(go env GOPATH)/bin:$PATH" # or use GOBIN if customized
govulncheck ./...
go mod verify
```

Record the tool version, scan date and findings. Evaluate reachable vulnerabilities before release; do not blindly update all dependencies or change the pinned Laravel Go version. Pin a reviewed scanner version when setting up CI. `go mod verify` verifies the downloaded module cache against expected hashes, not whether dependencies are safe.

References: https://go.dev/doc/security/vuln/ and https://www.postgresql.org/docs/18/explicit-locking.html
