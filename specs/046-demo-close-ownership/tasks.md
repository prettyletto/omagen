# Tasks: Protect Demo Cleanup Ownership

**Input**: Design documents in this directory (`spec.md`, `plan.md`, `research.md`, `data-model.md`, `contracts/demo-close.md`, `quickstart.md`).

**Tests**: Required by FR-006 and the repository constitution; add regression and behavioral coverage before implementation.

**Organization**: Tasks are ordered by user story. User Story 2 follows User Story 1 because both use the same Close sequence and safe rejection is a prerequisite to normal cleanup.

## Phase 1: Setup

No project setup or new dependency is required; the Go backend and standard-library `os.Root` are already available.

## Phase 2: Foundational

No shared infrastructure change is required. The existing selected session directory is the root anchor.

## Phase 3: User Story 1 — Protect unrelated resources (Priority: P1)

**Goal**: Reject invalid persisted Demo ownership before any window or workspace action and preserve external resources and recovery state.

**Independent Test**: A corrupted saved path with an external sentinel returns an error before fake Hyprland dispatch, leaves the sentinel unchanged, and retains `demo-state.json`.

### Tests for User Story 1

- [x] T001 [US1] Add external-sentinel and malformed/sibling `DemoDir` regression cases with a fake Hyprland dispatch log in `backend/internal/demo/service_test.go`.
- [x] T002 [US1] Add symlinked session/Demo path and post-action Demo-entry replacement cases, asserting no escape, partial-stage error text, and retained state in `backend/internal/demo/service_test.go`.

### Implementation for User Story 1

- [x] T003 [US1] Add session-rooted Demo state loading and pre-action validation in `backend/internal/demo/service.go`, enforcing `DemoRecord.session_id`, `DemoRecord.demo_dir`, and `ExpectedDemoDirectory.name` from `data-model.md`.

**Checkpoint**: Invalid or unverifiable Demo state fails before fake window/workspace dispatch and does not mutate external resources.

## Phase 4: User Story 2 — Preserve normal Demo cleanup (Priority: P1)

**Goal**: Close a valid owned Demo, restore the prior workspace, clean the expected directory and state, and preserve successful no-op behavior.

**Independent Test**: A valid Demo closes owned windows, restores its prior workspace, removes its session-owned resources, and returns the existing result. An absent Demo directory and missing state remain supported.

### Tests for User Story 2

- [x] T004 [US2] Add valid cleanup, already-absent Demo directory, missing-state no-op, and selected legacy-session-directory behavioral cases in `backend/internal/demo/service_test.go`.

### Implementation for User Story 2

- [x] T005 [US2] Finish Close with identity rechecks, fixed-name `Root.RemoveAll`, state removal last, and errors that report completed stages while preserving `DemoRecord.session_id` and `DemoRecord.demo_dir` constraints in `backend/internal/demo/service.go`.
- [x] T006 [P] [US2] Document the session-rooted Demo Close ownership and recovery behavior in `docs/architecture/lifecycle.md`.

**Checkpoint**: Valid, missing-directory, missing-record, and unsafe-change paths all match the CLI contract.

## Phase 5: Polish & Cross-Cutting Concerns

- [x] T007 From `backend/`, set `GOCACHE=/tmp/omagen-gocache` and run `go test ./internal/demo ./internal/session`, `go test ./...`, `go test -race ./...`, and `go vet ./...`; from the repository root, build/verify the bundled backend with `scripts/build-backend.sh bin/omagen` and `scripts/verify-bundled-backend.sh`, then run `PATH=/usr/lib/qt6/bin:$PATH GOCACHE=/tmp/omagen-gocache ./scripts/v1-check.sh`.

Validation note: all automated checks passed. A live Omarchy/Hyprland desktop was unavailable, so interactive Demo Close validation remains a manual follow-up.

## Dependencies & Execution Order

### Phase Dependencies

- Setup and Foundational have no code tasks.
- User Story 1 precedes User Story 2 because both change and exercise the same `demo.Service.Close` path.
- Polish depends on all implementation and documentation tasks.

### User Story Dependencies

- **US1 (P1)**: Starts immediately; no other story dependency.
- **US2 (P1)**: Depends on the US1 close-state validation and rooted session handle.

### Within Each User Story

- Write regression/behavior tests before the corresponding implementation tasks.
- Keep changes to `service.go` and `service_test.go` sequential because they share files.
- T006 is independent of the backend code file and can proceed in parallel with T004/T005 after the approved behavior is fixed in this package.

## Parallel Opportunities

- Only T006 is marked parallel. It may be done alongside backend tests/implementation because it edits a separate architecture document.
- Do not parallelize T001–T005; they share `backend/internal/demo/service_test.go` or `service.go`.

## Parallel Example: User Story 2

```text
Task: T006 Document the session-rooted Demo Close contract in docs/architecture/lifecycle.md
```

## Implementation Strategy

Complete the safety regression tests and implementation first, then complete normal cleanup tests and rooted cleanup behavior. Finish the lifecycle contract note and all validation gates before handoff. Both user stories are required for this issue; there is no reduced MVP that leaves the valid close flow unverified.
