# Feature Specification: Verify Tester Installer Provenance

**Feature Branch**: `codex/issue-53-installer-provenance`

**Created**: 2026-12-04

**Status**: Approved for implementation (user delegated SDD decisions and approval)

**Input**: User description: "Prevent the exact-commit tester installer from executing a fetched checkout until its bundled backend executables have verifiable provenance. Distinguish trustworthy provenance or source-build comparison from fingerprints, verify all shipped executables, and require user confirmation before installation."

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Verify a pinned tester checkout before installation (Priority: P1)

A tester chooses an immutable Omagen commit and runs the tester bootstrap. Before any script or executable from that checkout runs, the bootstrap verifies that both bundled backend executables correspond to the selected commit through trusted build evidence or a deterministic local source build.

**Why this priority**: The bootstrap currently installs a fetched checkout and executes its bundled backend without verifying that the binaries match the reviewed source. This is the primary supply-chain gap.

**Independent Test**: Use disposable checkout fixtures and recording commands to prove that verification of both executables finishes before the fetched installer or backend can run; alter or omit either executable and verify that installation is blocked.

**Acceptance Scenarios**:

1. **Given** a full commit SHA with valid provenance for both executables from the expected repository, workflow, and source commit, **When** the bootstrap runs, **Then** it verifies both executables before executing any fetched checkout code.
2. **Given** a checkout without usable provenance and an already-installed matching build toolchain, **When** the bootstrap rebuilds both executables from the selected checkout's sources, **Then** installation may continue only when both rebuilt files match the checked-in files byte for byte.
3. **Given** missing, invalid, mismatched, or incomplete provenance and no matching local build toolchain, **When** the bootstrap runs, **Then** it exits without executing fetched checkout code.
4. **Given** either checked-in executable differs from its verified build evidence, **When** the bootstrap checks it, **Then** it exits before running the fetched installer or executable.

### User Story 2 - Publish verifiable provenance for each shipped backend executable (Priority: P1)

The repository's verified build workflow records provenance for both `bin/omagen` and `bin/omagen-studio`, so testers can independently validate either executable against the exact source commit.

**Why this priority**: The current CI workflow attests only one of the two shipped backend executables, which leaves the package incompletely covered.

**Independent Test**: Inspect the workflow's attestation subject list and use a test verifier to require each executable to be checked against the exact commit and expected workflow identity.

**Acceptance Scenarios**:

1. **Given** a successful eligible CI build, **When** provenance is published, **Then** both shipped backend executables are subjects of the same verified source build.
2. **Given** an attestation from another repository, workflow, or source commit, **When** the bootstrap evaluates it, **Then** that evidence is rejected.

### User Story 3 - Understand the evidence and choose whether to run the installer (Priority: P2)

A tester sees the selected commit, fingerprints for both executables, and which verification method succeeded. The bootstrap explains that fingerprints identify files but do not prove origin or source correspondence, then asks for an explicit interactive confirmation before installation.

**Why this priority**: Provenance reduces uncertainty about where binaries came from, but it does not determine whether the selected source is safe. Testers need clear evidence and a deliberate decision before running the installer.

**Independent Test**: Provide successful verification in a disposable test and assert that declined or non-interactive confirmation prevents the fetched installer from running.

**Acceptance Scenarios**:

1. **Given** both executables pass verification, **When** the bootstrap reaches installation, **Then** it prints both SHA-256 fingerprints and the verification method, and requires an affirmative interactive response.
2. **Given** the tester declines or no interactive terminal is available, **When** the bootstrap reaches confirmation, **Then** it exits without executing fetched code.
3. **Given** only fingerprints or executable metadata are available, **When** the bootstrap evaluates evidence, **Then** it does not accept those values as verification.

### Edge Cases

- One executable has valid provenance and the other does not.
- Provenance lookup is unavailable, but the exact pinned local build toolchain is installed.
- The selected source requires a different or unavailable toolchain version.
- A source rebuild succeeds but one or both byte comparisons fail.
- The tester invokes the bootstrap without a full commit SHA or cancels confirmation.
- An attestation verifies cryptographically but names an unexpected source repository, workflow, or commit.
- The selected source itself may be unsafe; provenance establishes build origin and file correspondence, not code safety.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The tester bootstrap MUST continue to require and check out a full immutable commit SHA before considering installation.
- **FR-002**: The tester bootstrap MUST verify both bundled backend executables before executing any script or executable from the fetched checkout.
- **FR-003**: A provenance record MUST be accepted only when its cryptographic verification ties the executable to the `prettyletto/omagen` repository, the expected bundled-backend verification workflow, and the exact selected source commit.
- **FR-004**: When suitable provenance is unavailable, the bootstrap MAY verify the package by rebuilding both executables from the fetched source using the already-installed, exact pinned toolchain and byte-for-byte comparisons. This fallback MUST NOT execute helper scripts from the fetched checkout or download a toolchain as a substitute for the local pinned toolchain.
- **FR-005**: The bootstrap MUST fail closed if either executable is missing, neither the complete provenance path nor the complete rebuild-and-compare path succeeds, the exact local toolchain is unavailable when rebuilding is required, or either required comparison fails.
- **FR-006**: SHA-256 fingerprints and executable metadata MAY be displayed as review information, but MUST NOT satisfy the verification requirement by themselves.
- **FR-007**: After successful verification and before running the fetched installer, the bootstrap MUST display the selected commit, both fingerprints, and the verification method, and MUST require an affirmative interactive confirmation. A missing terminal or declined confirmation MUST stop installation.
- **FR-008**: The repository's eligible CI workflow MUST produce build provenance for both bundled backend executables from the exact commit whose package passed the reproducible-build check.
- **FR-009**: Verification failure or cancellation MUST leave the host installation untouched and remove only the temporary fetched checkout.

### Key Entities *(include if data involved)*

- **Pinned checkout**: The fetched repository snapshot selected by a full commit SHA.
- **Bundled executable**: Either backend executable shipped with the selected checkout.
- **Build provenance evidence**: A cryptographically verifiable statement associating an executable's digest with a repository, workflow, and source commit.
- **Rebuild comparison**: Evidence that a bundled executable is byte-identical to a deterministic build from the selected source using the pinned local toolchain.
- **Installation confirmation**: The tester's affirmative interactive decision to execute the fetched installer after verification.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: In every automated failure case, neither the fetched installer nor either fetched executable is invoked before both executable checks succeed.
- **SC-002**: Successful CI attestation validation covers both shipped backend executables and enforces the exact repository, workflow, and source commit.
- **SC-003**: In fallback tests, both exact-toolchain rebuilds must compare equal byte for byte; a missing toolchain or one mismatching file blocks installation.
- **SC-004**: Every successful verification displays both fingerprints and its evidence method, and no installer execution occurs without an affirmative interactive confirmation.
- **SC-005**: Fingerprint-only evidence never results in an installation attempt.

## Assumptions

- Testers select and inspect the exact source commit themselves; provenance does not certify that the source code is safe.
- GitHub artifact attestations are available only for eligible workflow runs. Other commits, including experimental commits, can use the local reproducible-build path when its exact pinned toolchain is already installed.
- The normal Omarchy plugin-manager installation path and runtime behavior are outside this feature; only the tester branch bootstrap and its evidence workflow change.
- The bootstrap's existing temporary-directory cleanup remains responsible for deleting its temporary fetched checkout.
