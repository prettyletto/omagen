# Tasks: Reproducible Private Desktop Release Runs

**Input**: Design documents from `/specs/072-reliable-private-desktop/`

**Prerequisites**: spec.md, clarifications.md, plan.md, research.md, quickstart.md

**Tests**: Required by issue #72 and FR-001–013. Focused runner/readiness/report tests precede implementation; private desktop evidence is separate from automated checks.

## Phase 1: Setup

**Purpose**: Establish deterministic assets and a fail-closed result contract.

- [x] T001 Create synthetic image fixtures and hashed inventory in `fixtures/private-desktop/`; verify no user-file dependency.
- [x] T002 [P] Define run/case report and allowed statuses in `scripts/private-desktop/`: `PASS`, `FAIL`, `BLOCKED`, `NOT_RUN`, `INCOMPLETE`.

## Phase 2: Foundational

**Purpose**: Make isolation, inventory, and cleanup prerequisites for every scenario.

- [ ] T003 Add prerequisite/runtime inventory in `scripts/private-desktop/` for candidate SHA, Omarchy/Hyprland/Quickshell, private HOME/XDG/Wayland/D-Bus/process group, manifests, fixtures, and `NoNewPrivs`.
- [ ] T004 [P] Add ownership-scoped cleanup tests in `scripts/tests/test_private_desktop_cleanup.py` for startup failure, scenario failure, timeout, and interruption; preserve artifacts and avoid broad host process kills.
- [x] T005 Add status aggregation and prerequisite blocking tests in `scripts/tests/test_private_desktop_release_run.py`.

## Phase 3: User Story 1 - Launch a reproducible private release desktop (Priority: P1)

**Goal**: Start an exact candidate with stock private Omarchy, separate plugin packages, verified identity, and unconditional cleanup.

**Independent Test**: Start and stop a private run; verify candidate/isolation metadata, separate manifests, active plugin identity, expected layers, no fallback, retained artifacts, and exact session cleanup.

### Tests for User Story 1

- [ ] T006 [P] [US1] Add `shell listPlugins` parsing tests for true/false/missing `pretty.omagen.bar.active` and layer/fallback evidence in `scripts/tests/test_private_desktop_plugin_identity.py`.
- [ ] T007 [P] [US1] Add entry point checks for exact SHA, stock config, private paths, and separate manifests in `scripts/tests/test_private_desktop_release_run.py`.

### Implementation for User Story 1

- [ ] T008 [US1] Implement `scripts/private-desktop-release-run.zsh` as the single run entry point composing candidate staging, readiness, scenarios, artifact collection, and cleanup.
- [x] T009 [US1] Stage real Omarchy/Quickshell and separate `pretty.omagen` and `pretty.omagen.bar` packages from their manifests under the run-owned private HOME in `scripts/private-desktop/`.
- [x] T010 [US1] Require private `shell listPlugins` to report `pretty.omagen.bar.active == true`, corroborate expected Omagen layers, and reject native fallback or layer-namespace-only identity in `scripts/private-desktop/`.
- [ ] T011 [US1] Implement signal/timeout cleanup against the exact session ID and owned process group while preserving diagnostics in `scripts/private-desktop/`.

## Phase 4: User Story 2 - Prove native input and image selection (Priority: P1)

**Goal**: Prove keyboard/pointer effects on a private control and Omagen and actual portal URI return before dependent release flows.

**Independent Test**: Observe input state changes on both targets and a repository fixture loaded through a real portal URI; force readiness failures and verify dependent flows become blocked.

### Tests for User Story 2

- [ ] T012 [P] [US2] Add keyboard control/Omagen and focus diagnostic tests in `scripts/tests/test_private_desktop_input_readiness.py`.
- [ ] T013 [P] [US2] Add pointer move-versus-click fixture tests in `scripts/tests/test_private_desktop_input_readiness.py`; movement without click effect must fail readiness.
- [ ] T014 [P] [US2] Add native/fallback portal-result and blocked-flow tests in `scripts/tests/test_private_desktop_portal_readiness.py`.

### Implementation for User Story 2

- [x] T015 [US2] Implement session-scoped keyboard probes with visible expected-state checks on control then Omagen in `scripts/private-desktop/`.
- [ ] T016 [US2] Implement reviewed session-scoped pointer probe and require an isolated click fixture before pointer-driven flows in `scripts/private-desktop/`.
- [ ] T017 [US2] Implement real Omagen chooser/document portal URI readiness and successful fixture loading; document FUSE and isolated FUSE-capable VM/runner path in `scripts/private-desktop/` and `specs/072-reliable-private-desktop/quickstart.md`.
- [ ] T018 [US2] Gate dependent setup and image flows in `scripts/private-desktop-release-run.zsh`; direct URI or mocked chooser evidence remains fallback-only.

## Phase 5: User Story 3 - Execute and report the private release matrix (Priority: P2)

**Goal**: Record per-case lifecycle evidence for current and legacy private runtimes without implicit passes for missing cells.

**Independent Test**: Execute available qualified cases, verify expected results and cleanup, and ensure an unavailable pre-0.57 cell prevents an overall complete pass.

### Tests for User Story 3

- [ ] T019 [P] [US3] Add per-case report tests for setup, Preview/restore, disposable Apply, Demo cleanup, interrupted recovery, and install/upgrade/uninstall/rollback in `scripts/tests/test_private_desktop_scenario_matrix.py`.
- [ ] T020 [P] [US3] Add independent current/pre-0.57 matrix aggregation tests, with unavailable cell `INCOMPLETE`, in `scripts/tests/test_private_desktop_scenario_matrix.py`.

### Implementation for User Story 3

- [x] T021 [US3] Define Omarchy 4.6 / Hyprland 0.57+ and separate pre-0.57 cells in `scripts/private-desktop/matrix.json`.
- [ ] T022 [US3] Implement readiness-qualified sequencing, disposable Apply destination, expected-state assertions, and per-case artifact collection in `scripts/private-desktop/`.
- [ ] T023 [US3] Implement per-case cleanup and interrupted-state recovery restricted to the run-owned private home in `scripts/private-desktop/`.
- [ ] T024 [US3] Generate a report separating package gates from interactive outcomes; overall `PASS` requires every required gate/cell/case to pass in `scripts/private-desktop/`.

## Phase 6: Polish & Cross-Cutting Concerns

- [x] T025 [P] Update `docs/development/ui-testing.md` and `skills/testing-omagen/SKILL.md` with entry point, matrix, readiness gates, `NoNewPrivs`, FUSE/VM alternative, statuses, and cleanup procedure.
- [x] T026 Run focused runner/fixture tests, relevant Go/QML checks, `qmllint` when available, and `GOCACHE=/tmp/omagen-gocache ./scripts/v1-check.sh`; record outcomes separately from live evidence.
- [ ] T027 Run qualified private Omarchy 4.6 / Hyprland 0.57+ and pre-0.57 VM/runner cases; save per-case evidence, stop exact sessions, and mark unavailable cells incomplete.

## Dependencies & Execution Order

- Setup and foundational tasks T001–T005 precede all stories.
- US1 identity and cleanup T006–T011 precede interactive flows.
- US2 readiness T012–T018 gates US3; failed prerequisites mark dependent flows `BLOCKED`.
- US3 T019–T024 requires US1 and qualified US2 readiness.
- T025 can proceed once result/status contracts stabilize. T026 precedes live validation T027.

## Parallel Opportunities

- T001/T002; T004/T005; tests T006/T007, T012/T013/T014, and T019/T020 can proceed independently after the report contract is set.
- Current and pre-0.57 matrix cells run independently, each in its own private session.

## Implementation Strategy

1. Establish fixtures, result model, preflight, and cleanup tests.
2. Deliver US1 and prove exact candidate, isolation, plugin identity, and cleanup in a short private smoke run.
3. Deliver US2 and prove control/Omagen input and native portal readiness before release flows.
4. Deliver US3 across each available runtime cell and capture every case.
5. Update operator guidance, run focused and full local gates, then complete private validation.

**MVP**: US1 demonstrates a reproducible, identified, safely cleaned private shell run. It does not establish portal or release-flow coverage; US2 and US3 remain required for that claim.
