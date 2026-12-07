# Laravel Go Permission

[![CI](https://github.com/Vitorpignataro/laravel-go-permission/actions/workflows/ci.yml/badge.svg)](https://github.com/Vitorpignataro/laravel-go-permission/actions/workflows/ci.yml)
[![Security](https://github.com/Vitorpignataro/laravel-go-permission/actions/workflows/security.yml/badge.svg)](https://github.com/Vitorpignataro/laravel-go-permission/actions/workflows/security.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

[Usage examples](examples/README.md) · [Contributing](CONTRIBUTING.md) · [Security policy](SECURITY.md) · [Changelog](CHANGELOG.md) · [CI](docs/ci.md) · [Performance baseline](docs/performance-baseline.md)

> Working title — a flexible authorization toolkit for Go, with Laravel Go as its first framework integration.

Laravel Go Permission aims to provide an idiomatic, database-backed authorization library for Go applications. Inspired by the developer experience of `spatie/laravel-permission`, it starts with role-based access control (RBAC) and is designed to evolve toward attribute-based access control (ABAC) and other policy-driven authorization mechanisms.

**Status:** early development, pre-release. The public API, module name and database schema may change before the first release. Not yet recommended for production use.

## Features and progress

| Feature | Status |
| --- | --- |
| Laravel Go package registration | Implemented in the project |
| PostgreSQL RBAC schema and migrations | Implemented in the project |
| Framework-independent authorization contracts | Implemented in the project |
| Role and permission domain models | Implemented in the project |
| PostgreSQL role CRUD and pagination | Implemented and locally validated |
| PostgreSQL permission CRUD and cascade deletion | Completed according to local development progress |
| User, role and permission assignments | Completed per local development progress |
| Effective permission evaluation | Completed per local development progress |
| Public permission manager | Completed according to local development progress |
| Standard HTTP and Laravel Go middleware | Completed locally per developer checklist; raw HTTP/regression logs not independently reviewed |
| Resource policy composition and native Laravel integration | Completed locally per developer checklist |
| Dedicated PostgreSQL test environment, native HTTP integration and fuzz tests | Completed locally, as reported by the developer |
| Security model, concurrency regressions and PostgreSQL benchmarks | Completed locally as reported; benchmark output reviewed, security logs not independently reviewed |
| CI workflows, contributor documentation and release preparation | Added; first GitHub Actions run pending |
| Cache, audit events and additional databases | Planned |
| ABAC, policy composition and multi-tenancy | Future |
| ReBAC and additional framework integrations | Future |

## Requirements

- Go 1.27.4 or a compatible later version (current development baseline).
- Laravel Go v0.1.0 for framework integration.
- PostgreSQL for persistence (the initial supported database).
- A PostgreSQL driver compatible with `database/sql`; the integration tests use `pgx/v5`.
- Docker and Docker Compose are useful for the local development environment.

## Development setup

The module is not published yet. Use a local checkout of the library and the Laravel Go lab application.

```bash
cd ~/projects/personal/laravel-go-permission
go mod tidy
go test -count=1 ./...
```

In the Laravel Go application, register the local module (adjust the path to your checkout):

```bash
go mod edit -require=github.com/Vitorpignataro/laravel-go-permission@v0.0.0
go mod edit -replace=github.com/Vitorpignataro/laravel-go-permission=/absolute/path/to/laravel-go-permission
```

Add the package import to `bootstrap/app.go`:

```go
import permission "github.com/Vitorpignataro/laravel-go-permission"
```

Include the package in the existing `laravel.Options` configuration, preserving all other fields and registered packages:

```go
Packages: []laravel.Package{
    permission.New(),
},
```

Configure the application's PostgreSQL connection, then run:

```bash
go mod tidy
go build ./...
laravel migrate
laravel migrate:status
```

## Architecture

The authorization core and domain models do not depend on the Laravel framework. Framework integration and storage are separate concerns. The initial storage adapter uses parameterized PostgreSQL queries through `database/sql` and receives a caller-owned database handle or transaction.

```text
laravel-go-permission/
├── authz/                       # Generic authorization contracts and validation
├── rbac/                        # RBAC evaluator and permission checker
├── models/                      # Domain entities, inputs and pagination
├── contracts/                   # Persistence interfaces and domain errors
├── migrations/                  # Laravel Go schema migrations
├── internal/
│   └── repository/
│       └── postgres/            # PostgreSQL role, permission, assignment and authorization adapter
├── middleware/                  # Shared rules and HTTP / Laravel adapters
├── policy/                      # Global permission AND resource condition
│   └── laravel/                 # Native typed policy adapter
├── manager_laravel.go           # Request-scoped Laravel authorization reader
├── manager.go                   # Public manager construction
├── manager_management.go        # Role, permission and assignment operations
├── manager_authorization.go     # Evaluation and authorization helpers
├── manager_test.go              # Public API tests
├── permission.go                # Laravel Go package registration
├── permission_test.go
├── go.mod
├── go.sum
└── README.md
```

The generic `authz.Evaluator` contract is intended to support multiple authorization strategies. The RBAC evaluator is the first implementation. The public manager was introduced in stage 7. Stage 8 introduces shared authorization rules, a standard HTTP adapter and a native Laravel Go adapter. Stage 9 composes a global RBAC permission with a mandatory resource condition and adds a native typed Laravel policy adapter.

### PostgreSQL repository (stages 3–4)

The internal PostgreSQL adapter implements role and permission CRUD, exact-name lookups, ordered offset-based pagination, and domain error mapping. It accepts a caller-owned `*sql.DB` or `*sql.Tx` through `DBTX`. The adapter is intentionally internal; applications should use the public manager rather than importing it directly.

- Missing roles and permissions map to their respective not-found errors.
- Unique constraint violations map to `contracts.ErrConflict`.
- Operational errors and context cancellation are preserved through error wrapping.
- Deleting a permission removes its role and direct subject assignments via foreign-key cascades, without deleting unrelated permissions or roles.
- Renaming a permission preserves its assignments by ID but changes its name-based authorization meaning; management operations must be protected by the application.

Role CRUD has passed local PostgreSQL integration tests. Stage 4 was completed according to the reported development progress; its detailed test output was not independently reviewed. Stage 5 was completed according to reported development progress; detailed test output was not independently reviewed. Stage 6 adds authorization evaluation and was completed according to the reported development progress. Stage 7 adds the public manager.

### Assignment repository (stage 5)

The adapter implements `contracts.AssignmentRepository`: grant, revoke and synchronize role permissions, subject roles and direct subject permissions, plus subject assignment cleanup. Grants and revocations are idempotent. Sync deduplicates IDs, validates referenced entities and applies only the changes required, preserving the timestamps of retained assignments. An empty or nil slice removes all assignments of the selected type.

All assignment writes use a PostgreSQL transaction and transaction-level advisory locks scoped to the subject or role. Subject roles, direct permissions and cleanup share the same subject lock. Entity references are validated with row-level key-share locks; missing targets fail without changing the assignment set. The adapter uses READ COMMITTED isolation; caller-owned transactions must use that isolation level and must not be used concurrently. Savepoints isolate each assignment operation inside a caller-owned transaction; the caller retains commit/rollback ownership. If savepoint recovery fails, the caller must roll back the outer transaction.

All cooperating writers must use the same locking protocol. Direct SQL changes can bypass it. Deadlocks, context cancellation and database errors are surfaced to callers; there is no automatic retry. Clearing assignments is not equivalent to deleting an identity or preventing later grants; the application owns identity lifecycle coordination. This MVP assumes a single identity namespace.

## Database schema

| Table | Purpose |
| --- | --- |
| `prbac_roles` | Role definitions |
| `prbac_permissions` | Permission definitions |
| `prbac_role_permissions` | Permissions granted to roles |
| `prbac_user_roles` | Roles assigned to subjects |
| `prbac_user_permissions` | Permissions granted directly to subjects |

Role and permission IDs are numeric. Subject identifiers are opaque strings (up to 191 characters). The library does not own the application's user table; consumers must remove subject assignments when deleting or reusing identities. The initial model assumes a single identity namespace and does not provide tenant or guard isolation.

### Authorization semantics (stage 6)

Effective RBAC permissions are the union of direct permissions and permissions inherited from assigned roles. Permission names are exact matches. No role, including `admin`, grants implicit access. The RBAC evaluator rejects requests containing a resource rather than silently ignoring that field. Resource ownership and attribute restrictions must be enforced separately until an appropriate evaluator is implemented.

`rbac.NewEvaluator(checker)` accepts the narrow `rbac.PermissionChecker` interface and returns an implementation of `authz.Evaluator`. The PostgreSQL adapter implements `contracts.AuthorizationRepository`, with `EXISTS` checks for roles, direct permissions and effective permissions, plus ordered name lists. Effective checks use one SQL statement; name lists deduplicate using `UNION`. Absent identities and permission names yield false or empty lists, not operational errors. A missing role ID in `ListRolePermissionNames` returns an empty list.

The evaluator returns a denied zero-value decision on invalid input, context cancellation or any checker error, even if the checker also returns true. No cache is used. Callers must supply the authoritative primary connection; the library cannot enforce routing or prevent revocation races between a decision and a later protected write. Resource-specific enforcement and composition are provided separately by the stage 9 policy package. The repository is internal; the public manager exposes a construction path in stage 7.

```go
// checker is an injected rbac.PermissionChecker.
evaluator, err := rbac.NewEvaluator(checker)
if err != nil {
    return err
}
decision, err := evaluator.Evaluate(ctx, authz.Request{
    SubjectID: "42",
    Action: "invoices.read",
})
if err != nil {
    return err
}
if !decision.Allowed {
    return authz.ErrForbidden
}
```

## Public manager (stage 7)

The root `permission` package exposes a manager backed by the internal PostgreSQL repository and the RBAC evaluator. The existing `permission.New()` continues to register Laravel package components; it does not construct a manager. The module is still unpublished.

```go
import (
    "context"
    "database/sql"

    permission "github.com/Vitorpignataro/laravel-go-permission"
)

// db is an existing caller-owned primary PostgreSQL pool.
func configureAccess(ctx context.Context, db *sql.DB, subjectID string) error {
    manager, err := permission.NewManager(db)
    if err != nil {
        return err
    }
    role, err := manager.CreateRole(ctx, "manager")
    if err != nil {
        return err
    }
    perm, err := manager.CreatePermission(ctx, "invoices.read")
    if err != nil {
        return err
    }
    if err := manager.GrantPermissionToRole(ctx, role.ID, perm.ID); err != nil {
        return err
    }
    if err := manager.AssignRole(ctx, subjectID, role.Name); err != nil {
        return err
    }
    return manager.Authorize(ctx, subjectID, "invoices.read")
}
```

This is a one-time setup example for a trusted administrative caller, not an endpoint to expose to clients. Creating duplicate definitions returns `contracts.ErrConflict`. Use a caller-owned transaction for an atomic group of changes. A successful authorization check is not authentication and does not authorize individual resources.

### Management API

- Roles: `CreateRole`, `CreateRoleWithInput`, `FindRoleByID`, `FindRoleByName`, `ListRoles`, `UpdateRole`, `DeleteRole`.
- Permissions: `CreatePermission`, `CreatePermissionWithInput`, `FindPermissionByID`, `FindPermissionByName`, `ListPermissions`, `UpdatePermission`, `DeletePermission`.
- Assignments: `GrantPermissionToRole`, `RevokePermissionFromRole`, `SyncRolePermissions`, `AssignRole`, `AssignRoleToUser`, `RemoveRoleFromUser`, `SyncUserRoles`, `GrantPermissionToUser`, `RevokePermissionFromUser`, `SyncUserPermissions`, `ClearUserAssignments`.
- `AssignRole` takes a role name, resolves it under a row lock and inserts the association within the existing subject lock protocol and one transaction. Other assignment methods use numeric IDs for role and permission definitions.

### Authorization API

- `Evaluate(ctx, authz.Request)` delegates to the configured RBAC evaluator. Resource-level requests are rejected in this release.
- `Can`, `CanAny`, `CanAll` evaluate global permissions; `HasRole`, `HasAnyRole`, `HasAllRoles` check role membership. Role membership is not equivalent to permission authorization.
- `HasDirectPermission` checks only direct grants. `ListUserRoleNames`, `ListDirectPermissionNames`, `ListEffectivePermissionNames` and `ListRolePermissionNames` expose the corresponding name lists.
- `Authorize` returns `authz.ErrForbidden` for an ordinary denial, and preserves validation or operational errors. `Can` returns false with nil for a normal denial. All error paths deny access.
- Multi-name checks validate every name first, reject empty lists with `authz.ErrInvalidInput` and use one name-list query per call. Membership is evaluated in Go using exact string equality; the default PostgreSQL deployment must use deterministic, case-sensitive name equality. No persistent cache is used. This trades fetching the complete set for a consistent statement snapshot; targeted batch queries may be added later.

### Connection and transaction ownership

`NewManager(db)` accepts an existing `*sql.DB`; `NewManagerWithTx(tx)` accepts an existing `*sql.Tx`. Both reject nil handles but do not open, ping or close a database. The application must use a primary database and supply a valid context. Caller-owned assignment transactions must be READ COMMITTED and must not be shared concurrently. A transaction-bound manager can read uncommitted changes in its own transaction; its decisions are not evidence of committed grants for unrelated requests. The caller owns commit and rollback. If recovery from a failed savepoint fails, roll back the outer transaction. Manager values must be constructed with a constructor. No global singleton or automatic Laravel service registration is introduced by this stage. Stage 8 adds a separate read-only integration for Laravel-managed database contexts.

## Authorization middleware (stage 8)

The shared `middleware.Rule` evaluates a configured requirement through a `middleware.Checker`. The public Manager satisfies this interface. The adapters support `Require`, `RequireAny`, `RequireAll`, `RequireRole`, `RequireAnyRole` and `RequireAllRoles`.

### Laravel Go

```go
import (
    guardlaravel "github.com/Vitorpignataro/laravel-go-permission/middleware/laravel"
    "go.laravel.com/web"
)

// Inside the existing web route registration function:
guard := guardlaravel.NewFromContext()
route.Get("/permission-demo", func(r *web.Request) *web.Response {
    return web.Text("Access granted")
}).Middleware(guard.Require("demo.middleware.read"))
```

The native adapter reads the authenticated identity with `auth.ID(r)`. Ensure session authentication or an appropriate trusted request guard runs first. `NewFromContext()` obtains a request-scoped, read-only authorization checker via `permission.NewLaravelAuthorization`, using Laravel's existing database handle and primary-directed reads (`db.Writer`). It does not open or close an additional pool. The Laravel Go v0.1.0 adapter passes the `*db.DB` returned by `db.Writer(ctx)` directly to the repository; it does not treat that handle as a context. The compile-time assertion `_ postgres.DBTX = (*db.DB)(nil)` checks compatibility. Do not assume that authorization in a caller-owned transaction reflects committed grants visible to other requests. Use this adapter only in an initialized Laravel application context. Do not use this read-only construction path for administrative writes. `New(checker)` instead accepts an existing authorization checker such as a Manager backed by a primary connection.

### Standard net/http

```go
import (
    "net/http"
    guardhttp "github.com/Vitorpignataro/laravel-go-permission/middleware/http"
)

// resolveAuthenticatedSubject must read a trusted identity established
// by the application's authentication middleware, never a raw client header.
guard := guardhttp.New(manager, resolveAuthenticatedSubject)
mux.Handle("GET /invoices", guard.Require("invoices.read")(
    http.HandlerFunc(listInvoices),
))
```

The resolver has signature `func(*http.Request) (string, error)`. An empty ID with nil error represents an unauthenticated request. The checker and resolver must be safe for concurrent use. Authentication, bearer challenges where appropriate, session management and CSRF are the consuming application's responsibilities.

| Condition | Result |
| --- | --- |
| Authenticated and authorized | Continue to the next handler |
| Guest | 401 |
| Ordinary authorization denial | 403 |
| Invalid configuration, invalid authenticated identity, checker error or cancellation | 500 (handler not executed) |

Invalid or empty requirements fail closed; `Rule.Validate` allows explicit validation before serving requests. Rule inputs are copied to avoid mutation after registration. Error responses do not expose raw operational errors; errors are logged internally. Denial responses set `Cache-Control: no-store`; applications must separately configure caching of successful protected responses. A native Laravel authentication middleware placed before the authorization guard may redirect guests instead of returning 401.

These checks enforce global RBAC permissions and role membership only. Individual resource access must be checked separately. No implicit administrator bypass, permission cache, JWT verification or ABAC is introduced in stage 8.

### Middleware tests

```bash
go test -v -count=1 ./middleware ./middleware/http
go test -race -count=1 ./...
```

The new unit tests exercise rule dispatch, validation, cancellation, fail-closed errors, immutable configuration and HTTP handler short-circuiting. The native adapter must also be verified in the Laravel Go lab with real session authentication and database middleware. The local developer confirmed the lab setup and the PostgreSQL fixture: the test operator has one inherited read permission and no direct grants. The developer marked the stage 8 acceptance checklist complete. Individual HTTP responses and regression logs have not been independently reviewed.


### Native Laravel Go lab acceptance checks

The minimal Laravel Go starter used for development does not include registration or login routes. The separate lab application provides local-only registration, login and logout handlers using the framework's authentication, password hashing, sessions and CSRF protection. These handlers and HTML templates are not part of this library. Do not deploy the demo routes or use the lab authentication implementation as a production starter without a security review, login rate limiting and appropriate account lifecycle controls.

Use a dedicated test account and the following fixture in the lab:

- Role: `demo.middleware.operator`.
- Inherited permission: `demo.middleware.read`.
- No direct grants or additional demo roles at the start.
- A separate `demo.middleware.update` permission and `demo.middleware.admin` role are available for the remaining scenarios.

Assign permissions to the actual authenticated subject ID returned by the framework, not a guessed numeric ID. Because subject IDs do not have a foreign key into the application's user table, the application must manage identity lifecycle and avoid stale assignments or ID reuse. Do not accept a subject ID from untrusted request data.

| Endpoint | Guest | Authenticated operator | Operator with direct update grant |
| --- | --- | --- | --- |
| `/permission-demo/read` | 401 | 200 | 200 |
| `/permission-demo/update` | 401 | 403 | 200 |
| `/permission-demo/admin` | 401 | 403 | 403 |
| `/permission-demo/any` | 401 | 200 | 200 |
| `/permission-demo/all` | 401 | 403 | 200 |

These are expected responses, not captured HTTP test results. After granting the update permission, revoke the same direct grant and confirm that `/update` and `/all` return 403 again on a subsequent request without restarting the application. Verify that denial responses never execute the protected handler. An earlier authentication middleware may redirect a guest before the authorization guard runs. Use a separate unauthenticated browser session for guest tests.

The library's administrative API remains independent of the Laravel-managed read-only adapter. Stage 10 adds native Laravel HTTP integration tests; broader security testing remains future work. Resource-level policy composition is introduced in stage 9.

## Resource policies (stage 9)

Global permission checks are necessary but are not sufficient to authorize a specific record. The public `policy.Evaluate` function requires a global permission check **and** a non-nil resource condition. It validates the subject, action, resource type and resource ID; passes only subject and action to the RBAC permission checker; and invokes the resource condition only after the permission check succeeds. A false decision is an ordinary denial; any error or canceled context produces a denied decision with an error. Missing configuration and resources are rejected. There is no implicit administrator override.

```go
import (
    "context"
    "github.com/Vitorpignataro/laravel-go-permission/authz"
    "github.com/Vitorpignataro/laravel-go-permission/policy"
)

// manager, authenticatedID and invoice are application-owned values.
// Load invoice from trusted storage; do not trust client-supplied ownership.
decision, err := policy.Evaluate(ctx, manager.Can, authz.Request{
    SubjectID: authenticatedID,
    Action: "invoices.update",
    Resource: &authz.Resource{Type: "invoice", ID: invoice.ID},
}, func(_ context.Context, req authz.Request) (bool, error) {
    return invoice.OwnerID == req.SubjectID && invoice.Status == "pending", nil
})
// Only execute the protected operation when err == nil && decision.Allowed.
```

### Native Laravel Go policy adapter

`policy/laravel.Authorize` builds a typed native `auth.Ability[U]` and invokes `auth.Authorize` using the same request context. In Laravel Go **v0.1.0**, the ability is a `func(*U) error`; the adapter captures the request context rather than using the newer context-aware signature. The subject callback maps the authenticated model to the application's canonical subject ID. Authorization reads use `permission.NewLaravelAuthorization(ctx)` and the primary-directed database handle. Ordinary denial is mapped to the native `auth.Allow(false)` result; operational errors remain errors. Use this adapter only in an initialized Laravel context with the appropriate typed authentication guard. Native abilities deny guests by default (403); applications that require 401 can perform an authentication check first.

The lab uses the existing test operator and a dedicated `demo.policy.invoices.update` permission. Three synthetic server-side invoice records exercise ownership and record state. The GET endpoints only demonstrate an authorization decision and do not perform updates.

| Record | Owner / status | Without permission | With permission |
| --- | --- | --- | --- |
| 101 | Test operator / pending | 403 | 200 |
| 102 | Other identity / pending | 403 | 403 |
| 103 | Test operator / finished | 403 | 403 |

Run the policy core and native ability tests:

```bash
go test -v -count=1 ./policy/...
go test -race -v -count=1 ./...
```

The native adapter tests exercise the ability using `auth.AuthorizeFor` with explicit test users; they do not replace request-level tests with real Laravel authentication and database context. The lab response matrix is an acceptance expectation until tested locally.

### Security boundaries

Policies must use trusted, current resource data and must be invoked for every protected operation, even when a global middleware has already granted access. The library does not automatically load records, enforce tenant scopes, prevent record changes after authorization, or check that the application actually uses a policy. For real writes, use a suitable transaction, row locks or conditional writes and revalidate the resource state. The current RBAC evaluator continues to reject a non-nil Resource; `policy.Evaluate` deliberately checks only the global permission before applying the separate resource condition. This is explicit policy composition in Go, not a general ABAC rule engine, policy registry, or policy language.

## Testing

Run unit tests and static checks:

```bash
go fmt ./...
go vet ./...
go test -count=1 ./...
go test -race -count=1 ./...
```

PostgreSQL integration tests are opt-in. Use the isolated test environment below to apply the real migrations before running repository tests. Never use a production or application database for automated tests.

```bash
# Prepare the isolated database using the full runner first.
bash scripts/test.sh
PRBAC_TEST_DATABASE_URL='postgres://prbac:prbac_test@127.0.0.1:55432/prbac_test?sslmode=disable' \
  go test -v -count=1 ./internal/repository/postgres
```

The tests cover CRUD, duplicate names, missing records, pagination, input validation and error propagation. Stage 4 adds permission cascade deletion checks. Stage 5 adds idempotency, atomic synchronization, reference validation, cleanup and concurrent synchronization checks. Stage 6 adds evaluator unit tests and authorization integration tests for direct and inherited grants, exact names, deduplication, revocation, isolation between subjects, admin without implicit access and fail-closed behavior. Stage 7 adds public manager unit and PostgreSQL integration tests. The root package integration test is included in `go test -count=1 ./...` when `PRBAC_TEST_DATABASE_URL` is configured. Run against a dedicated database without unrelated writers. Most tests roll back their records; concurrency tests use committed fixtures and explicitly clean them up. PostgreSQL sequence values may still advance. When the environment variable is absent, database integration tests are skipped. The example credentials and disabled TLS are for local development only.

## Advanced testing (stage 10)

Stage 10 adds an isolated PostgreSQL 18 service (`compose.test.yaml`) bound to loopback port 55432, a repeatable test runner (`scripts/test.sh`), a public API / native Laravel HTTP integration suite under `tests/integration`, and fuzz targets for subject identifiers, permission names and policy composition. It uses the real package migrations through `laraveltest.Client.Command("migrate")`, not a duplicate SQL schema. The development database and lab accounts are not required.

```bash
bash scripts/test.sh
```

The script starts the dedicated Compose project `prbac-tests`, applies migrations before running the full suite, enables `-race`, serializes packages with `-p 1` to avoid interference between database fixtures, and writes `coverage.out` and `coverage.html`. The database is left running for inspection; stop and remove only the dedicated test container with:

```bash
docker compose -p prbac-tests -f compose.test.yaml down -v
```

The runner explicitly sets both `PRBAC_TEST_DATABASE_URL` (existing repository integration tests) and `PRBAC_E2E_DATABASE_URL` (new native HTTP tests) to the isolated local test database. The native integration test accepts only the documented local fixture DSN. Existing integration tests skip if their DSN is absent; a unit-only run is not evidence that PostgreSQL tests passed. `TestPrepareDatabase` is a separate opt-in setup test enabled with `PRBAC_PREPARE_DATABASE=1`. Never use a production database for this suite.

The native Laravel test boots a minimal application with the actual registered package and real PostgreSQL adapter. It uses `ActingAs` to supply authenticated identities, verifies guest denial, identity isolation, role membership, effective permissions, ownership and resource state, direct grants, revocation and fail-closed provider errors. It does not test password verification, cookie persistence, or login routes. The standard HTTP adapter is exercised against the same persisted grants using a test-only trusted resolver. All fixtures created through the public Manager are uniquely named; cleanup deletes only those fixtures. Revocation tests perform committed writes so subsequent HTTP requests can observe them. The test application does not use `RefreshDatabase` because the existing Manager opens separate SQL connections and needs committed data.

### Fuzz testing

Run one fuzz target at a time:

```bash
go test ./authz -run '^$' -fuzz '^FuzzValidateSubjectID$' -fuzztime=30s -parallel=2
go test ./models -run '^$' -fuzz '^FuzzValidateName$' -fuzztime=30s -parallel=2
go test ./policy -run '^$' -fuzz '^FuzzPolicyEvaluate$' -fuzztime=30s -parallel=2
```

Ordinary `go test ./...` runs the seed corpus but does not explore new inputs. Preserve any discovered failing corpus entries under `testdata/fuzz/` as regression tests after fixing the underlying issue. Fuzzing here checks input validation and fail-closed policy composition, not a full security audit. Coverage is a diagnostic rather than a proof of correctness; no coverage threshold is enforced before measuring the baseline. Stage 11 adds security and concurrency regression tests and a benchmark protocol. Stage 12 adds GitHub Actions CI and contributor documentation.

## Security principles

- Deny by default and fail closed on authorization errors (implemented in the RBAC evaluator, middleware and resource policy composition).
- Parameterize SQL queries and validate input.
- Keep the authorization data source consistent; use the primary database for access decisions.
- Make assignment synchronization atomic and protect revocation semantics.
- Do not trust subject identifiers or attributes supplied by untrusted clients.
- Protect all administrative role and permission management operations in the consuming application.
- Require both global permission and resource conditions for contextual operations; future ABAC composition requires explicit semantics.

## Security review and performance baseline (stage 11)

The design-level threat model and operating boundaries are documented in [docs/security.md](docs/security.md). New tests in `tests/integration/security_test.go` exercise literal names (including SQL-looking text and wildcards), identity isolation, visibility of uncommitted assignments, lock timeout, rollback, concurrent grant/revoke and atomic synchronization as observed by readers. The tests use the existing stage 10 setup helpers and the dedicated test database. The library does not automatically authorize administrative calls, enforce multi-tenancy, or invalidate already-issued decisions. Deadlocks, stale in-flight decisions and resource-state TOCTOU require application-level handling.

```bash
go install golang.org/x/vuln/cmd/govulncheck@latest
export PATH="$(go env GOPATH)/bin:$PATH"
./scripts/security.sh
```

This script verifies downloaded modules, runs static analysis and the vulnerability scanner, prepares the dedicated PostgreSQL database using the real migrations, and repeats the security regressions with the race detector. Record and review actual scanner findings; no scan result is claimed here. Do not use a production database.

The [benchmark protocol](docs/benchmark.md) covers 1,000, 10,000 and 100,000 synthetic subjects with 20 roles, 103 permissions and one role plus one direct grant per subject. `BenchmarkAuthorization` exercises inherited allow, direct allow and denied checks, serially and in parallel, through `Manager.Can` against real PostgreSQL. Fixture creation, cleanup and optional query plans are outside the timed measurement. The benchmark is explicitly opt-in and uses a pool capped at 16 connections. Run it separately from other tests:

```bash
./scripts/benchmark.sh
```

The runner writes `benchmark-results.txt`; retain the output with hardware, Go and PostgreSQL versions and commit information. The developer-reported baseline appears below. Vulnerability scan output has not been independently reviewed. Parallel ns/op is not per-request latency, and benchmark results do not prove production capacity. No cache, new indexes or production API changes are introduced in this stage. See the protocol for filters and optional `EXPLAIN (ANALYZE, BUFFERS)`.

## Performance

Local stage 11 benchmarks used Linux AMD64, Intel Core 7 240H, the PostgreSQL 18 Docker configuration and a 16-connection pool. No application-level authorization cache was used. The exact Go patch version, server version and commit were not included in the reported output.

| Synthetic identities | Inherited allow | Direct allow | Denied |
| ---: | ---: | ---: | ---: |
| 1,000 | 13,631 ops/s | 17,932 ops/s | 14,117 ops/s |
| 10,000 | 14,650 ops/s | 18,390 ops/s | 14,686 ops/s |
| 100,000 | 14,020 ops/s | 16,623 ops/s | 12,815 ops/s |

All values above are from `GOMAXPROCS=8` parallel runs. All measured scenarios reported 33 allocations and roughly 1,975–1,980 bytes allocated per operation. The separate 100,000-subject inherited-check EXPLAIN reported 0.115 ms execution time, 0.218 ms planning time and 15 shared-buffer hits. These are local measurements, not production throughput guarantees or HTTP request rates. See [the full baseline](docs/performance-baseline.md) and [benchmark protocol](docs/benchmark.md).

## Continuous integration (stage 12)

GitHub Actions runs code quality checks, the full PostgreSQL suite with the race detector, fuzz testing and vulnerability scanning. The integration job reuses `scripts/test.sh` and the actual migrations. The Go version comes from `go.mod`; official actions are pinned to full commit SHAs, and the workflow token is read-only. A scheduled scan checks the current vulnerability database weekly. Dependabot proposes dependency updates for review. No deployments or releases are triggered.

Coverage is published as a downloadable CI artifact and job summary; no external service or arbitrary percentage badge is configured. Full benchmarks remain local and are not a merge gate. The first CI run and branch protection configuration are pending verification. See [CI setup](docs/ci.md).

## Roadmap

| Stage | Deliverable | Status |
| --- | --- | --- |
| 0 | Project initialization and Laravel integration | Completed locally |
| 1 | Database schema and migrations | Completed locally |
| 2 | Authorization core, models and contracts | Completed locally |
| 3 | PostgreSQL role repository | Completed locally |
| 4 | PostgreSQL permission repository | Completed per local development progress |
| 5 | Assignment repository | Completed per local development progress |
| 6 | RBAC authorization evaluator | Completed per local development progress |
| 7 | Permission manager and public API | Completed per local development progress |
| 8 | Authorization middleware | Completed locally per developer checklist |
| 9 | Resource policy composition and native Laravel integration | Completed locally per developer checklist |
| 10 | Expanded unit and integration tests | Completed locally, as reported by the developer |
| 11 | Security, concurrency and benchmarks | Completed locally as reported; benchmark output reviewed, security logs not independently reviewed |
| 12 | Documentation and CI | Added; first remote run pending |
| 13 | First public release (v0.1.0) | Planned |

Completion statuses reflect reported local development progress. Stage 11 was reported complete and pushed (12 of 14 stages); the benchmark output passed, but vulnerability scanner and concurrency-test logs were not independently reviewed. Stage 12 must pass remote CI and repository configuration checks before release. No independent security audit or production readiness is established.

## Contributing

Read [CONTRIBUTING.md](CONTRIBUTING.md) for local setup, testing and review requirements. Report suspected vulnerabilities privately using [SECURITY.md](SECURITY.md).

## License

Distributed under the [MIT License](LICENSE), subject to the repository owner confirming the copyright notice and rights to license all included code.

## Acknowledgements

- [Laravel Go](https://laravel.com/go)
- [Spatie Laravel Permission](https://github.com/spatie/laravel-permission)
- [pgx](https://github.com/jackc/pgx)

This is an independent project, not an official Laravel or Spatie package.
