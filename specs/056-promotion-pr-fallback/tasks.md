---

description: "Implementation tasks for the manual promotion PR handoff"
---

# Tasks: Product Promotion Manual PR Handoff

**Input**: Design documents from `specs/056-promotion-pr-fallback/`

**Prerequisites**: `spec.md`, `plan.md`, `research.md`, and `data-model.md` are complete. Package approval was explicitly delegated by the responsible human on 2026-12-04.

**Tests**: The constitution requires a regression check for the reported failure. Write the workflow-contract check first and confirm it fails against the current workflow before changing the workflow.

**Organization**: Tasks are grouped by user story.

## Phase 1: Setup

No new runtime, CI, or dependency setup is needed. Use the existing documentation quality job.

## Phase 2: Foundational

No shared implementation prerequisite remains after package approval.

## Phase 3: User Story 1 - Generate a reviewable release branch (Priority: P1) 🎯 MVP

**Goal**: Preserve exact-source generation and push, then complete successfully with a useful manual PR handoff under the current Actions policy.

**Independent Test**: Run the regression check and verify exact-source validation and push remain, PR creation authority and `gh pr create` are absent, the successful summary contains all required handoff details, and failures before summary generation remain failures.

### Tests for User Story 1

- [x] T001 [P] [US1] Add a standard-library regression check in `scripts/test-product-docs-workflow.py` for source verification, release push, no PR-write permission or automatic PR creation, downstream success-summary contents, and hard-failure ordering; run it against the current workflow and confirm it fails. The check failed against the original workflow on the prohibited authority/command and missing handoff, then passed after implementation.

### Implementation for User Story 1

- [x] T002 [US1] Remove `pull-requests: write` and the `gh pr create` step from `.github/workflows/product-docs.yml`; append the release branch, full source SHA, `main` target, compare link, suggested PR title, and complete review body to `$GITHUB_STEP_SUMMARY` only after a successful push (FR-001 through FR-005, FR-008; SC-001 through SC-003 and SC-005).
- [x] T003 [US1] Invoke `scripts/test-product-docs-workflow.py` from the existing documentation job in `.github/workflows/quality.yml` without adding a job or external dependency (FR-002 through FR-005, FR-008; SC-001 through SC-003 and SC-005).

**Checkpoint**: The local regression check passes and a promotion can finish after branch push without Actions PR-creation permission.

## Phase 4: User Story 2 - Open a traceable PR from the generated branch (Priority: P1)

**Goal**: Make the manual PR step clear and retain the existing stable review and provenance boundary.

**Independent Test**: Follow the updated runbook against a successful workflow summary and confirm it directs the operator to create a PR from the reported release branch to `main` with the supplied title and body; inspect the stable workflow to confirm its provenance checks were not changed.

### Implementation for User Story 2

- [x] T004 [P] [US2] Update `docs/development/release-process.md` to describe successful branch generation followed by manual PR creation, using the workflow summary's comparison link, title, and body (FR-006 and FR-007; SC-002 and SC-004).

## Phase 5: Polish & Cross-Cutting Concerns

- [x] T005 [US1, US2] Run the regression script, product source/projection and link checks, `git diff --check`, and `PATH="/usr/lib/qt6/bin:$PATH" GOCACHE=/tmp/omagen-gocache ./scripts/v1-check.sh`; inspect that stable provenance and projection checks remain unchanged (FR-001 through FR-008; SC-001 through SC-005). All passed. The first run used the default Qt 5 `/usr/bin/qmllint` and failed; rerunning with Qt 6 `qmllint` first in `PATH` passed the full gate. This dev checkout uses `--check-source` and projection fixtures instead of the stable-only root projection check.
- [x] T006 [US1, US2] Review the final diff against the approved scope, update this task list and issue #56 with the final spec path, and record the local validation results in the handoff (FR-006 through FR-008; SC-003 through SC-005). Issue #56 links to `specs/056-promotion-pr-fallback/spec.md` and carries `governance` and `ready-for-agent` labels; no commit or push was made.

## Dependencies & Execution Order

### Phase Dependencies

- **Setup / Foundational**: No additional work is required.
- **User Story 1**: Start with T001 and observe the failure before T002; run T003 after T001 exists. T002 and T003 modify separate workflow files, but T003 depends on the test path being available.
- **User Story 2**: T004 can proceed independently after approval.
- **Polish**: T005 and T006 follow all implementation tasks.

### User Story Dependencies

- **US1 (P1)**: Independent of US2; owns branch-generation behavior and its regression check.
- **US2 (P1)**: Uses US1's successful handoff fields; the documentation can be written independently, with integrated verification after US1.

### Parallel Opportunities

- T004 can be prepared in parallel with T001/T002 because it edits only the release guide.
- T002 and T003 edit separate workflow files, though T003 should run after the test script exists.

## Implementation Strategy

1. Write T001 and observe failure against the current workflow.
2. Complete US1 by changing the dispatch workflow and wiring the regression check into existing documentation CI.
3. Complete US2 by documenting the manual PR flow.
4. Run all focused checks and the repository gate; inspect the stable provenance contract.
