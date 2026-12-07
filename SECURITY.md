# Security policy

## Supported versions

The project is currently pre-release. There is no supported stable release or guaranteed patch schedule yet. Report issues affecting the default branch; after the initial release, the supported-version policy will be reviewed.

## Reporting a vulnerability

Do not publish suspected authorization bypasses, exploit details, credentials, or real user data in public issues, pull requests, or discussions.

Use the repository's Security tab → Advisories → Report a vulnerability (private vulnerability reporting must be enabled by the maintainer). If that option is unavailable, open an issue asking for a private security contact **without including any vulnerability details**.

Include the affected version/commit, environment, minimal reproduction using synthetic data, expected and actual behavior, security impact, prerequisites, and any suggested mitigation. Please coordinate disclosure with the maintainers and avoid testing against systems you do not own or have permission to test.

Reports are reviewed on a best-effort basis. No response-time SLA or bounty is promised.

## Scope and operating boundaries

- Authentication and trusted subject resolution are the consuming application's responsibility.
- Management APIs do not authorize their own callers. Restrict administration explicitly.
- Resource policies need authoritative resource state, appropriate tenant scoping and protections against concurrent resource changes.
- The library does not provide tenant isolation, revoke already-returned decisions, or promise global consistency across external transactions.
- Use the primary database, enforce TLS and least-privilege database access in production, and apply migrations with appropriate administrative credentials.

See [the threat model](docs/security.md) for architectural assumptions and [contribution guidelines](CONTRIBUTING.md) for security regression tests. Passing CI is not an independent security audit.
