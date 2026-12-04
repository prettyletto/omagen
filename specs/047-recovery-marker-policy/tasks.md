# Tasks: Recovery Marker Policy

**Input**: Design documents from `specs/047-recovery-marker-policy/`

**Prerequisites**: `spec.md`, `plan.md`, `research.md`, `data-model.md`, and `contracts/recovery-marker-policy.md`

**Tests**: The user explicitly requested that marker behavior be documented and tested. Only the existing Store-level distinction is implemented here; cleanup and recovery behavior tests are reserved for the linked implementation issue.

**Organization**: Tasks below complete the policy issue only. No cleanup or recovery implementation is included.

## Phase 1: Setup

**Purpose**: Create the issue-linked specification package.

- [x] T001 Generate the resolved Spec Kit specification and quality checklist in `specs/047-recovery-marker-policy/`

## Phase 2: Foundational

**Purpose**: Record the ownership and recovery decision before defining test expectations.

- [x] T002 Record the missing-marker and corrupt-marker decision in `docs/adr/0007-missing-active-session-marker-policy.md`
- [x] T003 Document current source evidence and rejected policy alternatives in `specs/047-recovery-marker-policy/research.md`

## Phase 3: User Story 1 - Preserve an orphaned session (Priority: P1)

**Goal**: Define the behavior needed to retain and explicitly recover a session when its active marker is missing.

**Independent Test**: Review the contract matrix for a plain session, prepared Apply, persisted Demo state, multiple candidates, blocked session start, and failed recovery.

### Tests for User Story 1

- [x] T004 [US1] Specify cleanup, Begin, Apply, Demo, and recovery test cases in `specs/047-recovery-marker-policy/contracts/recovery-marker-policy.md`

### Documentation for User Story 1

- [x] T005 [US1] Define candidate and resource ownership boundaries in `specs/047-recovery-marker-policy/data-model.md`
- [x] T006 [US1] Specify the policy, acceptance scenarios, and implementation boundary in `specs/047-recovery-marker-policy/spec.md`

## Phase 4: User Story 2 - Distinguish corrupt marker state (Priority: P1)

**Goal**: Preserve the existing distinction between no active marker and an invalid marker.

**Independent Test**: Run the Store unit test and verify absence returns no active session without error while malformed content returns `ErrActiveSessionCorrupt`.

### Tests for User Story 2

- [x] T007 [US2] Add a passing missing-versus-corrupt marker test in `backend/internal/session/active_store_test.go`

### Documentation for User Story 2

- [x] T008 [US2] Record corrupt-marker fail-closed behavior in `specs/047-recovery-marker-policy/contracts/recovery-marker-policy.md`

## Phase 5: Polish and Policy Handoff

**Purpose**: Make the package reviewable and identify the separate behavior change gate.

- [x] T009 [P] Add reviewer verification steps in `specs/047-recovery-marker-policy/quickstart.md`
- [x] T010 Complete the specification quality checklist in `specs/047-recovery-marker-policy/checklists/requirements.md`
- [x] T011 Create linked behavior implementation issue [#59](https://github.com/prettyletto/omagen/issues/59); require its issue-specific approved specification before any source changes in `specs/047-recovery-marker-policy/plan.md`
- [x] T012 Run the focused Store tests from `backend/` and record results in the issue handoff

## Dependencies and Execution Order

- T001 precedes all design and review tasks.
- T002 and T003 precede T004 through T008 because the test contract and requirements depend on the selected policy and source evidence.
- T007 verifies only the current marker-loading distinction; it does not assert that cleanup preservation or orphan recovery is implemented.
- T011 creates the behavior tracking issue. Its own specification and explicit implementation approval remain mandatory gates before any cleanup, session-start, status, or recovery behavior change begins.
- T012 depends on T007 and is recorded after validation.

## Follow-up Implementation Boundary

The linked implementation issue must map the behavior requirements and contract
cases in `spec.md` and `contracts/recovery-marker-policy.md` to executable
behavioral tests. It must cover session candidate discovery, zero-mutation
cleanup, Begin blocking, explicit recovery, prepared Apply, persisted Demo,
successful cleanup ordering, and failed recovery preservation. No task in this
policy package changes production behavior.
