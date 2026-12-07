## Summary

Describe the change and its motivation. Link related issues where applicable.

## Behavior and compatibility

Describe API, schema, permission semantics, transaction or dependency changes.

## Verification

Provide commands run and actual results. Explain skipped tests and remaining risks.

- [ ] Formatting, build and static analysis pass.
- [ ] Relevant unit and PostgreSQL integration tests pass (not skipped).
- [ ] Authorization denial, error and revocation paths are covered where applicable.
- [ ] Public API and security documentation are updated where applicable.
- [ ] No secrets, production data or generated coverage/benchmark artifacts are included.

## Security impact

Explain trust boundaries, privilege changes and fail-closed behavior, or state why this change does not affect them. Report suspected vulnerabilities privately according to SECURITY.md.
