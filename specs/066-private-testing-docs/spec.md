# Feature Specification: Private desktop testing guidance

**Issue**: [#66](https://github.com/prettyletto/omagen/issues/66)
**Branch**: `codex/issue-66-private-testing-docs`
**Status**: Approved under the user's explicit delegation of SDD decisions.

## User scenarios and acceptance

1. An agent testing Omagen interactively can start, inspect, stage, exercise, and stop a private desktop without targeting the user's live compositor or home.
2. A maintainer can reproduce the local release merge test, distinguish generated-file conflicts from successful checks, and identify incomplete desktop, portal, or hosted verification.
3. An agent changing an Omagen flow or contract knows to update affected tests, fixtures, automation, and testing guidance in the same change or explicitly record a blocker.

## Functional requirements

- **FR-001**: Root `AGENTS.md` requires private interactive desktop sessions and maintenance of affected testing assets and instructions when behavior, contracts, packages, or workflows change.
- **FR-002**: The UI testing guide documents private session identity, private HOME/config/plugin staging, safe service configuration, scoped inspection/input, cleanup, and limitations.
- **FR-003**: The guide records the local isolated release generation, merge conflicts, resolution, version/provenance checks, full package and offscreen QML results, and unperformed checks without presenting them as end-to-end success.
- **FR-004**: The repo-local `testing-omagen` skill must route interactive testing to the private workflow and prohibit host fallback or unverified pointer injection.
- **FR-005**: The guidance must describe the overlay/bar products separately and preserve recovery, ownership, and user-data boundaries.

## Clarifications

No material clarification is needed. The user explicitly requested private-only testing and keeping tests aligned with Omagen changes. The previous release test is historical evidence, not a current pass for later commits.

## Verification

Review the three changed documents against FR-001 through FR-005, check relative links and architecture context, and run the required packaging gate. No runtime behavior changes are in scope.
