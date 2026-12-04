# Tasks: Safe Uninstall and Recovery

**Input**: Design documents in this directory (`spec.md`, `plan.md`, `research.md`, `data-model.md`, `contracts/uninstall.md`, `quickstart.md`).

**Tests**: Required by FR-007 and the repository constitution. Write the disposable-home behavioral tests before changing the package or docs.

**Organization**: Tasks are grouped by user story; every acceptance scenario maps to tests, package delivery, or documentation work.

## Phase 1: Setup

No new project setup or dependency is required.

## Phase 2: Foundational

No shared infrastructure change is required. The existing `uninstall.sh` remains the lifecycle authority.

## Phase 3: User Story 1 — Remove Omagen safely (Priority: P1)

**Goal**: Make the recovery-aware uninstaller available from both installed package paths and verify it refuses to remove recovery tools when recovery cannot be verified.

**Independent Test**: In a temporary home, call the installed uninstaller with a recording backend and host command. Recovery must run before removal; missing, untrusted, failing, or incomplete recovery must leave packages and Omagen state in place.

### Tests for User Story 1

- [x] T001 [P] [US1] Extend `scripts/test-install-command.sh` to require an executable `uninstall.sh` in the installed overlay and invoke that installed path through its own package deletion.
- [x] T002 [P] [US1] Add temporary-home active-session recovery ordering, unavailable/symlinked/failing backend, and marker-retained refusal cases in `scripts/test-uninstall.sh`.
- [x] T003 [P] [US1] Assert a fresh repository package includes the executable uninstaller in `scripts/test-fresh-package.sh` for direct Omarchy Git-clone installs.

### Implementation for User Story 1

- [x] T004 [US1] Make `recover_active_session` in `uninstall.sh` return success after verifying the active marker is absent, while retaining a failing result when the marker remains.
- [x] T005 [US1] Copy `uninstall.sh` into the full overlay payload, reject a symlinked `DEST_DIR/uninstall.sh`, and set its executable mode in `install.sh`.
- [x] T006 [US1] Add `uninstall.sh` to the required package file list and register `scripts/test-uninstall.sh` in `scripts/v1-check.sh`.

**Checkpoint**: The repository clone and a full installer both deliver an executable uninstaller; running it from the installed path finishes after deleting its own package. Failed or unverifiable recovery leaves the recovery executable, both package directories, and Omagen state available.

## Phase 4: User Story 2 — Remove Omagen-owned residue safely (Priority: P1)

**Goal**: Prove that successful removal cleans Omagen-owned files and preserves resources that Omagen cannot claim.

**Independent Test**: Run the installed uninstaller against marked and unmarked fixtures in a temporary home, then compare expected paths, user sentinels, and native shell configuration.

### Tests for User Story 2

- [x] T007 [US2] Extend `scripts/test-uninstall.sh` with successful cleanup assertions for marked hooks/commands, settings, state, and cache, and preservation assertions for unmarked integrations, sibling settings, unrelated plugins, permanent themes, and `shell.json`.

**Checkpoint**: The test shows Omagen-specific residue is removed only after recovery while unrelated resources and host-owned shell configuration survive.

## Phase 5: User Story 3 — Find the supported removal path (Priority: P2)

**Goal**: Make the recovery-aware command the single documented user removal path.

**Independent Test**: Check all current product removal instructions for the installed uninstaller path; verify direct native removal is not presented as the standard command.

### Implementation for User Story 3

- [x] T008 [P] [US3] Replace direct plugin-manager removal examples with the installed uninstaller command and recovery explanation in `docs/product/README.md` and `docs/product/getting-started.md`.
- [x] T009 [P] [US3] Update the development removal guidance in `README.md` to distinguish the checkout uninstaller from the installed package uninstaller.
- [x] T010 [P] [US3] Add the executable uninstaller to the `pretty.omagen` overlay payload description in `docs/architecture/product-boundaries.md`.
- [x] T011 [US3] Add static checks for the canonical product removal commands and absence of raw package-removal examples in `scripts/test-uninstall.sh`.

**Checkpoint**: The canonical product README, getting-started guide, and development README all show the safe path, and the product README projection remains valid.

## Phase 6: Polish & Cross-Cutting Concerns

- [x] T012 Run `scripts/test-install-command.sh`, `scripts/test-uninstall.sh`, `scripts/promote-product-docs.py --check-source`, and `GOCACHE=/tmp/omagen-gocache ./scripts/v1-check.sh`; the full gate passed with `PATH=/usr/lib/qt6/bin:$PATH` set for Qt 6 `qmllint`. Live Omarchy/Hyprland removal was not run in this isolated environment.

## Dependencies & Execution Order

### Phase Dependencies

- Setup and Foundational have no code tasks.
- User Story 1 begins with tests and the successful-recovery status fix; its tests precede `uninstall.sh` and `install.sh` changes.
- User Story 2 extends the same uninstall fixture after the recovery test exists.
- User Story 3 edits documentation after the supported installed path is fixed in the spec and contract; it may run alongside the US1 package work because it edits separate files.
- Polish follows all implementation and documentation tasks.

### User Story Dependencies

- **US1 (P1)**: Starts immediately; no other story dependency.
- **US2 (P1)**: Depends on the installed-command fixture established in US1; it validates current uninstaller ownership behavior.
- **US3 (P2)**: Depends on the supported command path established by US1; otherwise independent of US2.

### Within Each User Story

- Write tests before package changes and run them in a disposable home.
- Keep test fixture changes sequential when they edit `scripts/test-uninstall.sh`.
- Keep `install.sh` packaging and `scripts/v1-check.sh` registration after the tests exist.
- Documentation files may be updated in parallel because they are distinct paths.

## Parallel Opportunities

- T001, T002, and T003 touch separate test files and can be prepared independently.
- T008, T009, and T010 touch separate documentation files and can be prepared independently.
- T007 and T011 both edit `scripts/test-uninstall.sh`, so they must be sequential.
- T004 precedes package delivery because successful recovery must complete before removal can continue.
- T005 and T006 are sequential: first deliver the file, then enforce the repository package/gate contract.

## Implementation Strategy

Complete the recovery ordering/refusal tests first, then make the uninstaller available in the curated installed package. Add ownership and sentinel assertions, update every current user removal guide, and finish with the focused tests and full repository gate. US1 and US2 both belong in the release; stopping after only the package copy would leave the cleanup behavior unverified, while stopping after only documentation would still leave curated installs without the uninstaller.
