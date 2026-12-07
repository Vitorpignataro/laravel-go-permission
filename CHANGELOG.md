# Changelog

Notable changes are recorded here. The project plans to use [Semantic Versioning](https://semver.org/) and the [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) format. The initial version remains in development until the v0.1.0 tag is published.

## [Unreleased]

### Added

- PostgreSQL RBAC migrations with `prbac_` table names, unique role and permission names, composite assignment keys and cascading relationship cleanup.
- Framework-independent authorization contracts, input validation and a public Manager for role, permission and assignment administration.
- Direct and inherited permission evaluation, exact name matching and any/all role and permission checks.
- Atomic assignment synchronization, transaction support, savepoints and per-subject/per-role advisory transaction locks.
- `net/http` and native Laravel Go authorization middleware, using primary-directed authorization reads for Laravel requests.
- Explicit RBAC AND resource-policy composition and typed Laravel Go abilities.
- Isolated PostgreSQL integration environment, native Laravel request tests, fuzz targets, race detection and coverage generation.
- Security regression tests and concurrency checks; PostgreSQL authorization benchmarks with up to 100,000 synthetic identities.
- GitHub Actions CI, vulnerability scanning, dependency update configuration, contribution guidelines and issue/PR templates.
- Initial documentation, threat model, benchmark protocol and reported local performance baseline.

### Limitations

- Initial persistence support is PostgreSQL. Laravel integration targets v0.1.0 of Laravel Go.
- No application-level authorization cache, automatic management authorization, multi-tenancy, general ABAC engine or ReBAC engine.
- No production readiness or independent security audit is claimed.
