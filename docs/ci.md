# Continuous integration

The GitHub-hosted Linux workflows use the Go toolchain selected from `go.mod`, read-only repository permissions, official actions pinned to verified commit hashes, and no deployment secrets. The workflow does not publish releases.

| Check | Workflow | Scope |
|---|---|---|
| Code quality | CI | Module verification, tidy diff, formatting, vet, build, unit tests with race detector |
| PostgreSQL integration | CI | Existing `scripts/test.sh`, real migrations, full race-enabled suite and coverage artifact |
| Fuzz testing | CI | Three independent targets, 30 seconds each |
| Vulnerability scan | Security | Module verification and govulncheck source analysis |

Pushes to `main` or `master`, PRs, and manual runs trigger CI and Security. Security also runs Mondays at 06:23 UTC on the default branch. Findings should be triaged; do not silently bypass failures. The scanner version is pinned; its vulnerability database is fetched at scan time. Dependency updates are proposed weekly via Dependabot, not auto-merged.

## Repository setup

1. Enable GitHub Actions and allow the referenced official actions. Keep the default workflow token read-only.
2. Push the workflows and confirm every check actually runs. Inspect PostgreSQL logs and verify database tests do not skip for missing configuration. `TestPrepareDatabase` is invoked separately by the existing test runner.
3. Configure a ruleset or branch protection on the actual default branch. Require pull requests and select the four observed status checks above. Do not guess their names before the first run; select the actual check contexts shown by GitHub.
4. Enable private vulnerability reporting in Settings → Advanced Security (or the equivalent security settings).
5. Consider requiring a review and preventing force pushes/deletion; use rules compatible with the repository's plan and solo-maintainer workflow.

The CI integration runner uses the existing Docker Compose project, not an additional PostgreSQL service. No production credentials or lab database are needed. Coverage is uploaded as a 14-day artifact and summarized on the job page. No arbitrary coverage threshold or external coverage service is configured. The build badge reflects the CI workflow; the Security badge reflects scanner execution, not an audit or guarantee.

Full database benchmarks are deliberately excluded from PR gates; hosted runner variance makes fixed throughput thresholds misleading. Run benchmarks locally or in a dedicated controlled environment. GitHub Actions SHA pins and scanner version should be reviewed as dependencies evolve. The PostgreSQL image tag and hosted runner image are not immutable, so the complete environment is not bit-for-bit reproducible.
