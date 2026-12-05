# Tasks: Omarchy 4.6 Full Bar Startup Compatibility

**Input**: Design documents from `/specs/068-screenmove-remap/`

**Prerequisites**: `spec.md`, `plan.md`, `research.md`, and `quickstart.md`

**Tests**: Required by the bug-fix specification and constitution. Write the QML policy tests and source-contract check first; confirm the source-contract check fails before removing the host dependency.

**Organization**: Tasks are grouped under User Story 1, the single independently testable startup and compatibility flow.

## Phase 1: Setup

**Purpose**: No new project structure or dependencies are needed.

## Phase 2: Foundational

**Purpose**: No shared infrastructure is required; issue #68, the issue branch, and approved design artifacts are in place.

## Phase 3: User Story 1 - Start the Omagen full bar after upgrading (Priority: P1)

**Goal**: Let `pretty.omagen.bar` load on Omarchy 4.6, preserve monitor-move behavior on pre-0.57 Hyprland, and retain Omagen's native-clone selection and visibility behavior.

**Independent Test**: QML behavior tests prove 0.56/0.57 policy decisions; the source-contract check fails before and passes after removing the host component; private desktop startup proves the configured 4.6 bar loads without fallback.

### Tests for User Story 1

- [x] T001 [P] [US1] [FR-003 / FR-005] Add `qml/tests/tst_OmarchyMoveCompatibility.qml` for the guard's 200 ms settle / 50 ms pulse, Hyprland 0.56/0.57/newer, malformed JSON, failed command, output truncation, and matching warning results; unknown versions must leave remapping disabled.
- [x] T002 [P] [US1] [FR-001 / FR-002 / FR-004] Add `scripts/test-omarchy-46-bar-startup.py` to reject removed host-type references and assert both full-bar surface bindings, visibility contracts, one startup probe, and warning handling.
- [x] T003 [US1] [FR-004] Add the source-contract check to `scripts/v1-check.sh` and confirm it fails against the current QML source.

### Implementation for User Story 1

- [x] T004 [US1] [FR-003 / FR-005] Add `bar/MonitorMovePolicy.js` and `bar/MonitorMoveGuard.qml` for tested version policy and legacy pre-0.57 remapping behavior; keep the guard disabled for unknown versions and return a tested warning result for probe failures.
- [x] T005 [US1] [FR-003] Add one `hyprctl version -j` probe to `OmagenBar.qml` and pass its compatibility result into the native-clone and replacement-surface paths.
- [x] T006 [US1] [FR-001 / FR-002 / FR-003] Replace the removed host component in `BarSurface.qml` and `NativeBarClone.qml` with the Omagen-owned guard, preserving native-clone selection and auto-hide behavior.
- [x] T007 [P] [US1] [FR-007 / SC-006] Update `docs/architecture/contracts/quattro-native-clone.md` to record Omarchy PR #17229 and the local compatibility adaptation.
- [x] T008 [P] [US1] [FR-007 / SC-006] Update `docs/development/ui-testing.md` and `skills/testing-omagen/SKILL.md` with private 4.5/4.6 bar startup and monitor-move checks.
- [x] T009 [US1] [SC-004] Run the version-policy QML tests, focused source-contract check, Qt 6 lint, and full `scripts/v1-check.sh` gate. The focused compatibility suite passed 10/10; the full QML behavior suite passed 80/80; focused guard lint, source-contract check, and package gate passed.
- [x] T010 [US1] [SC-001 / SC-003] Run private desktop smoke checks on Omarchy 4.6 and a pre-0.57 version when available; record versions, logs, selected bar path, and any unavailable check in the handoff. Private smoke used upstream Omarchy tag `v4.6.0` with Hyprland `0.57.2`; the configured Omagen bar loaded without the removed-type or QML config errors, and its bar layer followed a private monitor move. No pre-0.57 compositor was available; the policy behavior is covered by the 0.56 QML test.
- [x] T011 [US1] [FR-006 / SC-005] After private validation passes, apply the verified worktree to the maintainer's current session using the documented local development installer and restart the shell; do not use the live session for testing. `./dev-install.sh --skip-build` exited 0 after installing both plugin packages, rescanning/enabling the overlay, and restarting the shell.

## Dependencies

```text
T001 + T002 → T003
T001 + T002 + T003 → T004 + T005 → T006
T007 + T008 can run in parallel with implementation
T004 + T005 + T006 + T007 + T008 → T009 → T010 → T011
```

## Parallel Opportunities

- T001 and T002 touch separate test files and can be written in parallel.
- T007 and T008 are documentation-only tasks and can run in parallel with QML work once the compatibility policy is fixed.
- Automated validation must pass before private desktop validation; the verified build is applied to the live session only after private validation.

## Implementation Strategy

1. Add and run the QML version-policy tests plus source-contract check.
2. Integrate the source-contract check into the repository gate and confirm the old source fails.
3. Implement one version probe and local guard shared by the replacement and native-clone surfaces.
4. Update the native-clone maintenance record and private desktop test guidance.
5. Run focused QML tests, lint, and the complete package gate.
6. Run private desktop validation on 4.6 and pre-0.57 when available.
7. Install the validated worktree into the requested current session and restart its shell.

## Notes

- Do not change `pretty.omagen` or `pretty.omagen.bar` manifests, BarSpec values, or shell configuration ownership.
- Do not test against the user's live desktop or installed plugin. The final local installation is a requested deployment action after private validation.
- Keep other Omarchy 4.6 API removals in separate issues.
