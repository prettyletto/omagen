# Tasks: Repository Health Evidence Refresh

**Input**: Design documents in this directory (`spec.md`, `plan.md`, `research.md`, `data-model.md`, `quickstart.md`).

**Tests**: No new behavioral tests are needed. Run the documentation/context checks and the existing session package test after the comment-only correction.

**Organization**: Tasks are grouped by user story. All health-guide edits are sequential because they modify the same file; the test-comment correction is independent after approval.

## Phase 1: Setup

- [x] T001 Confirm the full selected `origin/dev` baseline SHA and current issue #45 adoption state in `specs/048-doc-health-refresh/research.md`.

## Phase 2: Foundational

- [x] T002 Link `specs/048-doc-health-refresh/spec.md` and record delegated approval in GitHub issue #48 before the first implementation edit (FR-010, SC-007).

## Phase 3: User Story 1 — Read a trustworthy repository health snapshot (Priority: P1)

**Goal**: Make the current status and evidence of the prior audit claims clear to contributors.

**Independent Test**: Compare the top status matrix and every prior audit section in `docs/development/architecture-health.md` with the current evidence matrix in `specs/048-doc-health-refresh/research.md`.

### Implementation for User Story 1

- [x] T003 Add the refresh date, exact baseline SHA, and a resolved/remaining/uncertain status matrix for every prior audit finding in `docs/development/architecture-health.md` (FR-001, FR-002, FR-008, SC-001, SC-002).
- [x] T004 Mark August test outcomes as historical, remove the stale package-coverage table from the current snapshot, and refresh the dated architecture size warnings in `docs/development/architecture-health.md` (FR-005, FR-007, SC-002).

## Phase 4: User Story 2 — Understand QML validation and plan status (Priority: P1)

**Goal**: Describe current QML behavior CI, local syntax lint, and active-plan indexes accurately.

**Independent Test**: Check the updated wording against the current `quality.yml`, `v1-check.sh`, `qml/tests/` count, `docs/README.md`, and `docs/plans/README.md`.

### Implementation for User Story 2

- [x] T005 Replace stale QML counts and distinguish hosted behavior tests from local `qmllint` in `docs/development/architecture-health.md`; record that both plan indexes already agree that no active plans are listed (FR-003, FR-004, SC-003, SC-004).
- [x] T006 Update resolved, remaining, and uncertain developer-documentation backlog items in `docs/development/architecture-health.md` using current CI, architecture, shader, and release-process evidence (FR-008, SC-002).

## Phase 5: User Story 3 — Find the correct owner for remaining safety work (Priority: P1)

**Goal**: Distinguish implemented Demo ownership work, historical Preview test timing, and pending markerless-session recovery.

**Independent Test**: Verify every remaining safety/policy paragraph has an issue link and approved-spec link, and that implementation status agrees with source and GitHub issue state.

### Implementation for User Story 3

- [x] T007 Update safety and lifecycle status wording in `docs/development/architecture-health.md` with current evidence and issue/spec links for #46, #47, and #59; preserve the distinction between the approved marker policy and pending #59 behavior (FR-002, FR-006, SC-005).
- [x] T008 [P] Correct the stale comment in `backend/internal/session/active_store_test.go` so it states that issue #59 behavior remains pending and that the test covers only missing-versus-corrupt marker loading (FR-009).

## Phase 6: Polish and Cross-Cutting Concerns

- [x] T009 Run `scripts/architecture-check.sh`, `python3 scripts/check-doc-links.py`, `GOCACHE=/tmp/omagen-gocache go test ./internal/session`, `git diff --check`, and `specify check`; report QML behavior tests as CI evidence only, not as a local run (SC-003, SC-006).
- [x] T010 Review the final `docs/development/architecture-health.md` against the accepted status matrix and update issue #48 with completion evidence without changing unrelated issue state (FR-001 through FR-010, SC-001 through SC-007).

## Dependencies and Execution Order

- T001 completes baseline evidence before spec analysis.
- T002 is the approval gate and must complete before T003–T008.
- T003/T004 precede T005/T006/T007 because the top-level status framework should exist before replacing individual sections; all guide edits are sequential.
- T008 can run after T002 independently of the health-guide edits, but it remains in User Story 3 because it corrects a safety-status statement.
- T009 and T010 depend on all content edits.

## Parallel Opportunities

- T008 can be edited independently from the guide, after the approval gate; the rest of the document tasks share one file and should remain sequential.

## Implementation Strategy

1. Record the evidence baseline and issue approval.
2. Update the health guide's status matrix and historical/current validation sections.
3. Correct the misleading markerless-session test comment without changing code behavior.
4. Run the focused documentation/context and session-package checks, then record completion on issue #48.
