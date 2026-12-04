# Tasks: Verify Tester Installer Provenance

**Input**: Design documents from this directory (`spec.md`, `plan.md`, `research.md`, `data-model.md`, `contracts/installer.md`, `quickstart.md`).

**Tests**: Required by FR-001–FR-009, the repository constitution, and the packaging recipe. Write disposable-checkout regression tests before changing verification or packaging behavior.

**Organization**: Tasks are grouped by user story and ordered by dependency. US1 covers the pre-execution proof; US2 covers CI evidence publication; US3 covers the tester-facing explanation and decision.

## Phase 1: Setup

No new project structure, dependencies, or environment setup is needed.

## Phase 2: Foundational

No shared application infrastructure is needed. The existing backend builder and verifier remain the canonical local rebuild path.

## Phase 3: User Story 1 — Verify a pinned tester checkout before installation (Priority: P1)

**Goal**: Prove both candidate executables against trusted CI provenance or a complete local deterministic rebuild before the candidate checkout can run.

**Independent Test**: Run `scripts/test-install-branch.sh` against a disposable local Git remote. An exact repository/workflow/commit attestation or two byte-identical rebuilds may reach confirmation; any missing or invalid evidence, mismatch, or unavailable local toolchain must leave the candidate install marker absent.

### Tests for User Story 1

- [x] T001 [US1] Add a disposable Git remote and fake-command integration test in `scripts/test-install-branch.sh` covering both attested binaries, exact repository/workflow/source-SHA constraints, fallback rebuild ordering, per-file mismatches, missing toolchain, hash-only rejection, failure cleanup, displayed fingerprints, PTY confirmation/decline/noninteractive behavior, and the workflow's two attestation subjects.

### Implementation for User Story 1

- [x] T002 [US1] Extend `scripts/build-backend.sh` with safe `--source-root`, `--output`, and exact local-toolchain-only options while preserving default build paths and canonical flags; enforce `VerificationEvidence.toolchain_version` from `data-model.md`.
- [x] T003 [US1] Extend `scripts/verify-bundled-backend.sh` to verify an alternate source root by invoking only the caller checkout's builder and byte-comparing both executables; enforce `BundledExecutable.present`, `VerificationEvidence.covered_paths`, and `VerificationEvidence.comparison_result` from `data-model.md`.
- [x] T004 [US1] Update `scripts/install-branch.sh` to enforce `PinnedCheckout.commit_sha`, `PinnedCheckout.actual_sha`, `PinnedCheckout.path`, and `PinnedCheckout.cleanup_owner`; verify both `BundledExecutable.relative_path` values with live GitHub attestations constrained by `VerificationEvidence.attestation_constraints`, record `VerificationEvidence.method` and `VerificationEvidence.covered_paths`, and fall back to the caller checkout's local deterministic verifier only when the complete attestation path is unavailable.

**Checkpoint**: Both executables have passed the same complete evidence path; no fetched helper script or executable has run.

## Phase 4: User Story 2 — Publish provenance for each shipped backend executable (Priority: P1)

**Goal**: Make the CI provenance attestation cover both backend executables after the existing reproducible-build gate succeeds.

**Independent Test**: The workflow declares both executable paths as attestation subjects, and the focused workflow contract test fails if either is omitted.

### Implementation for User Story 2

- [x] T005 [US2] Extend the attestation subject list in `.github/workflows/verify-bundled-backend.yml` to include both `bin/omagen` and `bin/omagen-studio` in the same eligible workflow run.
- [x] T006 [US2] Register `scripts/test-install-branch.sh` in `scripts/v1-check.sh` and enforce its presence in the required package file list.

**Checkpoint**: CI produces one commit-bound attestation subject set for both package executables, and the regression suite protects that contract.

## Phase 5: User Story 3 — Understand the evidence and choose whether to run the installer (Priority: P2)

**Goal**: Show what was verified and require deliberate interactive confirmation before running the selected source's installer.

**Independent Test**: With verification success in a PTY, affirmative input invokes the candidate installer; declined or unavailable terminal input never invokes it. Output explicitly labels SHA-256 as a fingerprint, not proof, and identifies the verification method.

### Implementation for User Story 3

- [x] T007 [US3] Add post-verification commit/fingerprint/evidence-method output and a TTY-only affirmative `yes` prompt to `scripts/install-branch.sh`, using `BundledExecutable.sha256` and enforcing `InstallationConfirmation.terminal_available`, `InstallationConfirmation.answer`, and `InstallationConfirmation.decision` from `data-model.md` before executing the fetched `dev-install.sh`.
- [x] T008 [US3] Update the tester-bootstrap guidance in `README.md` and `docs/development.md` to describe exact evidence, local fallback requirements, fingerprint limitations, and the interactive confirmation.

**Checkpoint**: A verified package still cannot run without the tester seeing its evidence method and confirming interactively.

## Phase 6: Polish & Cross-Cutting Concerns

- [x] T009 Run `scripts/test-install-branch.sh`, `scripts/verify-bundled-backend.sh`, and `PATH=/usr/lib/qt6/bin:$PATH GOCACHE=/tmp/omagen-gocache ./scripts/v1-check.sh`; record the live Omarchy test limitation in the handoff.

## Dependencies & Execution Order

### Phase Dependencies

- Setup and Foundational require no code changes.
- US1 starts with T001; do not implement verification until the disposable integration test exists.
- T002 precedes T003; T003 provides the trusted fallback invoked by T004.
- T004 precedes T007 because evidence output and confirmation must follow verification.
- T005 updates CI independently after its workflow assertion is present in T001; T006 registers the test after it exists.
- T008 can proceed in parallel with T005 after T001 because documentation and workflow files are distinct.
- T009 follows every implementation and documentation task.

### User Story Dependencies

- **US1 (P1)**: Independent; delivers fail-closed binary verification before candidate execution.
- **US2 (P1)**: Independent CI support for the attestation path in US1; its contract assertion is covered by T001.
- **US3 (P2)**: Depends on successful verification from US1; adds visible evidence and confirmation.

### Parallel Opportunities

- T005 and T008 touch separate files and may proceed in parallel after T001.
- T002, T003, T004, and T007 must remain sequential because they edit or consume adjacent helper contracts.
- T001 owns the new test file until the tests are complete; no other task edits it.

## Implementation Strategy

Implement the disposable test first and prove that it detects current unsafe behavior. Complete US1 so each path verifies both executables without running candidate helpers. Publish both CI subjects for US2, then add the evidence summary and confirmation for US3. Run the focused installer test and complete repository gate before handoff.
