# Implementation Plan: Verify Tester Installer Provenance

**Branch**: `codex/issue-53-installer-provenance` | **Date**: 2026-12-04 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `/specs/053-installer-provenance/spec.md`

## Summary

Harden `scripts/install-branch.sh` so the fetched package is not executed until both bundled backend executables are verified. First verify GitHub artifact attestations against the expected repository, workflow, and exact commit. If complete attestation verification is unavailable, rebuild both executables from the fetched backend sources using the local exact pinned Go toolchain and compare the bytes. The fallback uses builder code from the already-running checkout and never invokes fetched helper scripts. Display fingerprints as identifiers, explain the evidence method, and require interactive confirmation before `dev-install.sh` runs. Publish attestations for both binaries in the existing CI workflow.

## Technical Context

**Language/Version**: Bash on the existing Linux tester path; Go version is read from the candidate module but the fallback requires that exact toolchain already installed locally.

**Primary Dependencies**: Existing Git, `sha256sum`, GitHub CLI when available, and the repository's existing Go builder/verifier scripts. No new runtime package is required.

**Storage**: Temporary checkout and rebuild output under a private `mktemp` directory; no persistent state before user confirmation.

**Testing**: Disposable Git checkout, fake `git`/`gh`/`go` commands, a pseudo-terminal for confirmation cases, `scripts/test-install-branch.sh`, and `GOCACHE=/tmp/omagen-gocache PATH=/usr/lib/qt6/bin:$PATH ./scripts/v1-check.sh`.

**Target Platform**: Linux x86_64, matching the shipped backend executable and current branch installer.

**Project Type**: Omarchy plugin packaging and tester bootstrap.

**Performance Goals**: Attestation verification should avoid compiling the backend; fallback rebuild is allowed to take the normal local Go build duration.

**Constraints**: No fetched checkout script or executable may run until both files pass the same evidence path and the tester confirms. The local fallback cannot install/download a Go toolchain. Existing source SHA selection and cleanup behavior remain intact.

**Scale/Scope**: One tester bootstrap, two binary subjects, one existing CI workflow, focused test and documentation updates. No Go source, QML, plugin manifests, or host installation behavior changes.

## Constitution Check

- **Issue-linked, specification-first**: Issue #53 and this feature specification define the scope and testable criteria.
- **Ownership-aware safety**: Before confirmation, the bootstrap writes only its temporary checkout/build output. Failure cleanup deletes only that temporary directory. The test suite uses disposable homes and never runs a real Omarchy installation.
- **Bounded architecture**: Changes remain in packaging scripts, the backend builder/verifier CLI, CI provenance workflow, tests, and tester documentation. No runtime wire contracts change.
- **Testable verification**: Each FR maps to automated ordering, identity, mismatch, fallback, prompt, and workflow-subject tests.
- **Controlled release**: CI provenance is bound to exact commit and workflow identity; branch remains based on `origin/dev` and targets `dev`.
- **Simplicity**: Reuse the existing builder/verifier with optional source-root and local-toolchain arguments instead of adding a new build system.

**Gate result**: Pass. The user delegated SDD decisions and approval for this issue. No constitution deviation is proposed.

## Design and Verification

### Attestation path

After fetching and validating the exact commit, print SHA-256 fingerprints for both candidate executables with a clear statement that fingerprints are not proof. If `gh` is available, run `gh attestation verify` against each file with `--repo prettyletto/omagen`, `--signer-workflow prettyletto/omagen/.github/workflows/verify-bundled-backend.yml`, and `--source-digest "$actual_commit"`. Do not use an offline bundle; fetching current attestations from GitHub lets the verifier enforce the repository identity. Require both commands to succeed before selecting this path.

### Deterministic local fallback

If both attestations cannot be verified, call the local checkout's trusted verifier with the fetched checkout as a source root and local-toolchain-only mode. Extend `build-backend.sh` and `verify-bundled-backend.sh` so the local scripts can build and compare a candidate root without sourcing or invoking scripts inside that candidate root. Require the installed Go version to match `backend/go.mod`; use `GOTOOLCHAIN=local`, the existing canonical target/build flags, read-only module resolution, and byte-for-byte comparisons for both files. If unavailable or either comparison fails, stop.

### Execution and confirmation boundary

After one complete evidence path succeeds, print the commit, the fingerprints, and whether the evidence is a GitHub attestation or local reproducible build. Require a terminal and an explicit `yes` answer before running the fetched `dev-install.sh --skip-build`. A failed check, absent terminal, or negative answer exits through the existing temporary-directory cleanup.

### Test design mapped to acceptance criteria

| Acceptance criteria | Test design |
|---|---|
| FR-001, FR-002, FR-003, SC-001, SC-002 | Fake Git remote supplies exact commit; recording `gh` stub asserts both binaries are checked with exact repository, signer workflow, and source digest before fetched install runs. |
| FR-004, FR-005, SC-003 | Fake local Go command reports the exact pinned version and emits matching or mismatching outputs; assert builder path uses only local scripts and rejects missing toolchain or either mismatch. |
| FR-006, SC-005 | Assert displayed SHA-256 values do not allow the install marker to run when `gh` and Go fallback are unavailable. |
| FR-007, SC-004 | PTY-driven tests confirm affirmative execution, refusal after decline, and fail-closed noninteractive behavior. |
| FR-008 | Inspect CI workflow attestation subject list for both executable paths and run the workflow-contract test from the main gate. |
| FR-009 | Every failure/cancel case asserts the fetched installer marker is absent and only the temporary checkout is cleaned. |

## Project Structure

### Documentation (this feature)

```text
specs/053-installer-provenance/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── clarifications.md
├── contracts/installer.md
└── tasks.md
```

### Source Code (repository root)

```text
scripts/install-branch.sh
scripts/build-backend.sh
scripts/verify-bundled-backend.sh
scripts/test-install-branch.sh
scripts/v1-check.sh
.github/workflows/verify-bundled-backend.yml
README.md
docs/development.md
```

**Structure Decision**: Keep the feature within the existing packaging route. The installer orchestrates trust checks, existing build scripts own deterministic compilation/comparison, CI emits subjects, the new disposable fixture test proves ordering, and developer-facing guidance describes the trust boundary.

## Complexity Tracking

No constitution violations or additional dependencies are required.
