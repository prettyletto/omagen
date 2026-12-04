# Tasks: Orphan Session Recovery

**Input**: Design documents from `specs/059-orphan-session-recovery/`

**Prerequisites**: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/session-recovery.md](contracts/session-recovery.md)

**Tests**: Required by the specification. Write behavioral tests first and confirm they fail before implementing each story.

## Format: `[ID] [P?] [Story?] Description`

- **[P]**: Different files and no dependency on an incomplete task.
- **[Story]**: User story covered by the task.
- Every task names its target file path.

## Phase 1: User Story 1 - Find and protect orphan sessions (Priority: P1)

**Goal**: Expose valid orphan records without mutation, preserve all linked resources during cleanup, and reject new sessions until recovery completes.

**Independent Test**: With one and multiple valid records and no marker, status lists all IDs, cleanup removes no bytes or paths, and `Begin` fails without creating a new marker. A corrupt marker returns the integrity error without mutation.

### Tests for User Story 1

- [x] T001 [P] [US1] Add candidate enumeration tests for one/multiple records, primary and legacy roots, corrupt marker, and invalid directory preservation in `backend/internal/session/store_test.go`.
- [x] T002 [P] [US1] Add status and Begin tests for the additive candidate fields, one/multiple orphan rejection, no new marker, and corrupt marker retention in `backend/internal/session/service_test.go`.
- [x] T003 [P] [US1] Add cleanup tests that snapshot candidate records, preview aliases, Apply staging/backup data, Demo state, protocol journals, and unrelated sentinels before and after cleanup in `backend/internal/cleanup/service_test.go`.
- [x] T004 [P] [US1] Add CLI JSON and error tests proving status additions are backward-compatible and begin reports recovery-required without changing existing commands in `backend/internal/cli/cli_test.go`.

### Implementation for User Story 1

- [x] T005 [US1] Add the read-only orphan candidate model and validated primary/legacy directory enumeration in `backend/internal/session/model.go` and `backend/internal/session/store.go`, following `data-model.md` for `OrphanCandidate.session_id`, `OrphanCandidate.created_at`, `OrphanCandidate.workflow`, and `OrphanCandidate.apply_phase`.
- [x] T006 [US1] Extend `StatusResult` and make `Status` list candidates while marker absence is read-only; make `Begin` reject candidates under the mutation lock in `backend/internal/session/model.go` and `backend/internal/session/service.go`, following `data-model.md` for `Status.recovery_required` and `Status.orphan_candidates`.
- [x] T007 [US1] Add recovery-required candidate fields to cleanup results and return before any cleanup sweep when candidates exist in `backend/internal/cleanup/model.go` and `backend/internal/cleanup/service.go`, following `data-model.md` for `CleanupResult.recovery_required` and `CleanupResult.orphan_candidates`.

**Checkpoint**: Story 1 is independently complete when candidate discovery, cleanup preservation, Begin rejection, and corrupt-marker fail-closed behavior pass their focused tests.

## Phase 2: User Story 2 - Recover one explicitly selected session (Priority: P1)

**Goal**: Recover only the selected candidate through Demo, Apply, session, and preview owners, then delete its record only after every earlier stage succeeds.

**Independent Test**: Seed two candidates and select one by ID. Assert exact owner order, baseline verification, cleanup and deletion for only the selected record, and unchanged data for the other candidate. Inject an error at every stage and assert the selected record remains available.

### Tests for User Story 2

- [x] T008 [P] [US2] Add Apply orphan-resolution tests for prepared commit/rollback, native inspection and commit verification, exact owner-marker checks, selected temporary-directory cleanup, backup handling, and restore failures in `backend/internal/apply/service_test.go`.
- [x] T009 [P] [US2] Add orphan baseline, verification, preview-cleanup, and finalization failure tests proving the session record and required recovery data remain in `backend/internal/session/recovery_test.go`.
- [x] T010 [P] [US2] Add a coordinator test harness that asserts Demo → Apply → baseline → preview → finalization order and proves omitted/invalid IDs call no owner in `backend/internal/cli/orphan_recovery_test.go`.
- [x] T011 [P] [US2] Add a persisted Demo recovery test showing failed owned-window/workspace close retains the Demo state and stops later recovery in `backend/internal/demo/service_test.go`.

### Implementation for User Story 2

- [x] T012 [US2] Add an Apply-owner orphan resolver that requires an explicitly validated candidate under the already-held mutation lock and settles prepared state without deleting the session record in `backend/internal/apply/service.go`.
- [x] T013 [US2] Add a session-owner orphan recovery method that requires the marker to remain absent, restores and verifies the baseline, invokes preview cleanup, and finalizes only after success while retaining the record on failure in `backend/internal/session/service.go`.
- [x] T014 [US2] Add a CLI recovery coordinator that serializes the full owner sequence under the session mutation lock and supports `session recover <session_id>` while preserving no-argument active recovery in `backend/internal/cli/session_cmd.go` and `backend/internal/cli/orphan_recovery_test.go`.
- [x] T015 [US2] Reject `session cancel <orphan_id>` before closing Demo or changing files, directing the caller to explicit recovery; preserve active-session Cancel in `backend/internal/session/service.go`, `backend/internal/session/service_test.go`, `backend/internal/cli/session_cmd.go`, and `backend/internal/cli/cli_test.go`.

**Checkpoint**: Story 2 is complete when success removes only the selected record after Demo, Apply, baseline, and preview stages, and each injected failure leaves enough state for another attempt.

## Phase 3: Polish & Cross-Cutting Concerns

- [x] T016 Update the lifecycle engine contract for read-only orphan status, cleanup blocking, Begin rejection, explicit-ID recovery, and shared-lock ordering in `docs/architecture/contracts/engine.md`.
- [x] T017 Add the missing Go build artifact ignore patterns to `.gitignore` so generated binaries and test outputs stay out of the worktree.
- [x] T018 Run focused and full Go tests, race tests, vet, and the packaged backend provenance gate; record unavailable live Omarchy/Hyprland checks in the handoff using `specs/059-orphan-session-recovery/quickstart.md`.
- [x] T019 [P] [US1] Add uninstall integration tests for absent-marker session entries in both primary and legacy roots, symlinked roots into user data, unsafe cleanup JSON, session state appearing during cleanup, and mutation-lock exclusion during removal in `scripts/test-uninstall.sh`.
- [x] T020 [US1] Make `uninstall.sh` fail closed for markerless/unsafe session roots and unsafe cleanup results, then recheck state under the shared mutation lock and hold that lock through state deletion.
- [x] T021 Run the uninstall test, full Go/race/vet gates, and Qt 6 packaged gate after the uninstall preservation change; update the handoff and final check status.
- [x] T022 [US2] Add a regression test that makes deletion of a legacy-root candidate fail and asserts exactly one candidate plus its persisted bar snapshot remain available for a successful retry in `backend/internal/session/recovery_test.go`.
- [x] T023 [US2] Keep the bar snapshot until session-record deletion succeeds; if snapshot deletion fails after record deletion, restore the record and saved snapshot so recovery remains retryable in `backend/internal/session/service.go`.
- [x] T024 Run the focused orphan recovery test, full Go/race/vet gates, and Qt 6 packaged gate after the initial snapshot retry fix; update the final check status.
- [x] T025 [US2] Restore failed orphan deletions to the candidate's original primary or legacy root, preventing duplicate session IDs from making retry ambiguous in `backend/internal/session/store.go` and `backend/internal/session/service.go`.
- [x] T026 [US2] Run the focused legacy-root retry regression, full Go/race/vet gates, and Qt 6 packaged gate after root-aware restoration; update the final check status. The full Qt 6 v1-check gate passed on 2026-12-04, including Go tests, race tests, vet, and bundled backend provenance.

## Dependencies & Execution Order

### Phase Dependencies

- **User Story 1**: Start after the spec package review; its test tasks T001–T004 precede implementation T005–T007.
- **User Story 2**: Depends on Story 1 candidate enumeration and lock-guarded Begin/status behavior. Write T008–T011 before T012–T015.
- **Uninstall integration**: Add T019's regression tests before T020; it depends on the cleanup result and candidate listing from US1.
- **Polish**: Depends on both stories and uninstall integration.
- **Finalization retry fixes**: Add T022's legacy-root failure-injection test before T025; T026 reruns the full gates for the root-aware retry guarantee in FR-008/SC-005.

### User Story Dependencies

- **US1** can be completed and tested independently.
- **US2** depends on US1's candidate enumeration and cleanup/Begin safeguards; it adds the explicit owner sequence.

### Parallel Opportunities

- T001, T002, and T003 can be prepared in separate package test files in parallel.
- T008, T009, T010, and T011 can be prepared in separate package test files in parallel after the US1 APIs are settled.
- Implementation tasks touching `session` and `apply` are sequential where they share the mutation-lock contract; do not parallelize those edits.

## Implementation Strategy

1. Implement US1 first and prove marker-missing behavior cannot delete or obscure candidates.
2. Implement US2 as an explicit-ID recovery path with a shared mutation lock and the existing service owners.
3. Run all issue-mapped behavioral tests and repository gates before handoff.
4. Verify that uninstall cannot bypass markerless-session preservation before it removes state or cache roots.

## Notes

- [P] marks tasks in separate files with no dependency on an incomplete task.
- Tests are required by FR-001 through FR-014 and must fail before the matching behavior is implemented.
- No task authorizes committing, pushing, merging, or opening a pull request.
