# Laravel Go Permission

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
| User, role and permission assignments | Stage 5 — implementation provided, local validation pending |
| Effective permission evaluation | Planned |
| Permission manager and Laravel middleware | Planned |
| Laravel policy integration | Planned |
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
├── models/                      # Domain entities, inputs and pagination
├── contracts/                   # Persistence interfaces and domain errors
├── migrations/                  # Laravel Go schema migrations
├── internal/
│   └── repository/
│       └── postgres/            # PostgreSQL role, permission and assignment adapter
├── permission.go                # Laravel Go package registration
├── permission_test.go
├── go.mod
├── go.sum
└── README.md
```

The generic `authz.Evaluator` contract is intended to support multiple authorization strategies. RBAC will be implemented first. The public permission manager and framework middleware are not yet available.

### PostgreSQL repository (stages 3–4)

The internal PostgreSQL adapter implements role and permission CRUD, exact-name lookups, ordered offset-based pagination, and domain error mapping. It accepts a caller-owned `*sql.DB` or `*sql.Tx` through `DBTX`. The adapter is intentionally internal; applications should use the future public manager rather than importing it directly.

- Missing roles and permissions map to their respective not-found errors.
- Unique constraint violations map to `contracts.ErrConflict`.
- Operational errors and context cancellation are preserved through error wrapping.
- Deleting a permission removes its role and direct subject assignments via foreign-key cascades, without deleting unrelated permissions or roles.
- Renaming a permission preserves its assignments by ID but changes its name-based authorization meaning; management operations must be protected by the application.

Role CRUD has passed local PostgreSQL integration tests. Stage 4 was completed according to the reported development progress; its detailed test output was not independently reviewed. Stage 5 adds assignment management; its local integration tests are pending. Authorization evaluation and public manager APIs remain planned.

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

### Authorization semantics (planned for v0.1)

Effective RBAC permissions are the union of direct permissions and permissions inherited from assigned roles. Permission names are exact matches. No role, including `admin`, grants implicit access. Resource ownership and attribute restrictions must be enforced separately until an appropriate evaluator is implemented.

## Testing

Run unit tests and static checks:

```bash
go fmt ./...
go vet ./...
go test -count=1 ./...
go test -race -count=1 ./...
```

PostgreSQL role, permission and assignment integration tests are opt-in. Start the local PostgreSQL instance and apply the library migrations using the Laravel Go lab before running them. Use a disposable development/test database only, never a production database.

```bash
PRBAC_TEST_DATABASE_URL='postgres://postgres:postgres@127.0.0.1:5432/laravel?sslmode=disable' \
  go test -v -count=1 ./internal/repository/postgres
```

The tests cover CRUD, duplicate names, missing records, pagination, input validation and error propagation. Stage 4 adds permission cascade deletion checks. Stage 5 adds idempotency, atomic synchronization, reference validation, cleanup and concurrent synchronization checks. Run against a dedicated database without unrelated writers. Most tests roll back their records; concurrency tests use committed fixtures and explicitly clean them up. PostgreSQL sequence values may still advance. When the environment variable is absent, database integration tests are skipped. The example credentials and disabled TLS are for local development only.

## Security principles

- Deny by default and fail closed on authorization errors (required for the future evaluator and middleware).
- Parameterize SQL queries and validate input.
- Keep the authorization data source consistent; use the primary database for access decisions.
- Make assignment synchronization atomic and protect revocation semantics.
- Do not trust subject identifiers or attributes supplied by untrusted clients.
- Protect all administrative role and permission management operations in the consuming application.
- Define explicit policy composition rules before combining RBAC with ABAC.

## Roadmap

| Stage | Deliverable | Status |
| --- | --- | --- |
| 0 | Project initialization and Laravel integration | Completed locally |
| 1 | Database schema and migrations | Completed locally |
| 2 | Authorization core, models and contracts | Completed locally |
| 3 | PostgreSQL role repository | Completed locally |
| 4 | PostgreSQL permission repository | Completed per local development progress |
| 5 | Assignment repository | In progress — local validation pending |
| 6 | RBAC authorization evaluator | Planned |
| 7 | Permission manager and public API | Planned |
| 8 | Authorization middleware | Planned |
| 9 | Laravel policy integration | Planned |
| 10 | Expanded unit and integration tests | Planned |
| 11 | Security, concurrency and benchmarks | Planned |
| 12 | Documentation and CI | Planned |
| 13 | First public release (v0.1.0) | Planned |

Completion statuses reflect the development sequence; independent CI and production readiness have not yet been established.

## Contributing

The project is under active initial development. Keep changes small, document public API behavior, add tests for new functionality and preserve the separation between authorization logic and persistence.

## License

MIT is the intended license. The license is not finalized until a `LICENSE` file is added to the repository.

## Acknowledgements

- [Laravel Go](https://laravel.com/go)
- [Spatie Laravel Permission](https://github.com/spatie/laravel-permission)
- [pgx](https://github.com/jackc/pgx)

This is an independent project, not an official Laravel or Spatie package.
