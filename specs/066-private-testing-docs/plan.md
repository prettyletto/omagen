# Plan: Private desktop testing guidance

**Issue**: #66
**Scope**: Documentation and agent process only.

## Design

- Put the mandatory private-only and test-maintenance rules in `AGENTS.md`.
- Replace the live-host UI guide with private session setup, two-plugin staging, verification, cleanup, and a dated local-release evidence record.
- Update the repo-local skill, skill prompt, and development indexes to route to private testing; retain the no-Apply and user-resource protections.
- Document incomplete keyboard, pointer, and portal coverage as observed limitations, not assumptions about all environments.

## Verification

Map FR-001 to the agent rule, FR-002/003/005 to the guide, FR-004/005 to the skill. Run relative link and architecture checks, `git diff --check`, and the repository gate with Qt 6. Record unavailable live checks. The user has delegated these SDD decisions and approval.
