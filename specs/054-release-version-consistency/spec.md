# Feature Specification: Release Version Consistency

**Feature Branch**: `codex/issue-54-version-mismatch`

**GitHub Issue**: [#54 — manifest and provenance versions disagree](https://github.com/prettyletto/omagen/issues/54)

**Created**: 2026-12-04

**Status**: Approved for implementation on 2026-12-04 under the user's delegated decisions and approvals for issue #54, after clarification and consistency review.

**Input**: User report that main promotion provenance records `v2.0.4` while both plugin manifests and the bundled backend still report `2.0.0`; user requests forward consistency without rewriting historical release tags.

## Clarifications

### Session 2026-12-04

- Q: Does `omarchy plugin update` use the manifest version to decide whether an installed plugin has an update? → A: No. The installed Omarchy 4.5.0-3 updater fetches `origin HEAD` and compares commit SHAs. The issue's update-blocking impact is unsupported for this updater; this change fixes package and release metadata consistency without claiming to alter update detection.
- Q: Should the generated release branch rewrite manifests, backend sources, or historical tags to match its provenance input? → A: No. Set the package version on `dev` before candidate validation; the promotion workflow validates and records that version while preserving the exact `dev` source snapshot. Existing tags and provenance commits remain unchanged.
- Q: What version should the forward package correction use? → A: `2.0.4`, because that is the latest main promotion's recorded release version and no `v2.0.4` tag exists. The next valid `v2.0.4` tag belongs on the exact stable `main` commit after a future reviewed promotion.

No critical clarifications remain unresolved.

## User Scenarios & Testing *(mandatory)*

### User Story 1 — Prepare a coherent package release (Priority: P1)

A maintainer updates the Omagen package version before a release candidate so the overlay manifest, full-bar manifest, backend, and bundled executables describe the same product release.

**Why this priority**: A versioned source snapshot is the package that users install and update; its artifacts must agree before release promotion can proceed.

**Independent Test**: Inspect both manifests and run the bundled backend version probe. All package version values report `2.0.4`, and the bundled binary provenance verifier passes.

**Acceptance Scenarios**:

1. **Given** the forward version correction is prepared on the issue branch, **When** package validation runs, **Then** the overlay manifest, full-bar manifest, and bundled backend version agree on `2.0.4`.
2. **Given** the release artifacts and backend source are prepared, **When** bundled-binary provenance verification runs, **Then** both packaged executables match reproducible builds from the checked-in backend source.

---

### User Story 2 — Promote only the version that was validated (Priority: P1)

A maintainer promotes the exact validated `dev` commit and records the same version as its package artifacts in release provenance.

**Why this priority**: Release provenance must identify the version of the source package that is actually being promoted.

**Independent Test**: A promotion request for `v2.0.4` succeeds against source artifacts version `2.0.4`; requests such as `v2.0.5` fail before the README or provenance file is changed and before any release branch is pushed.

**Acceptance Scenarios**:

1. **Given** both manifests and the bundled backend report `2.0.4`, **When** product-documentation promotion is run with release version `v2.0.4`, **Then** the generated provenance records `v2.0.4` and the release branch contains the exact requested `dev` source plus the generated README and provenance.
2. **Given** the package artifacts report `2.0.4`, **When** promotion is run with a different release version, **Then** promotion fails with the expected and actual versions and does not write generated files or push a release branch.
3. **Given** a generated release branch is opened against `main`, **When** stable promotion verification runs, **Then** it rejects provenance whose release version does not match both manifests and the bundled backend.

---

### User Story 3 — Preserve release history and update expectations (Priority: P2)

A maintainer follows a clear versioning procedure while users and contributors receive an accurate description of Omarchy's plugin update behavior.

**Why this priority**: The current mismatch must be corrected forward without rewriting published history or promising an update mechanism that does not exist.

**Independent Test**: Review the release process guide, current tag list, and installed Omarchy updater source. The guide says version changes happen on `dev` before candidate validation, stable tags are created only after the reviewed `main` merge, and `omarchy plugin update` checks Git commits rather than manifest version strings.

**Acceptance Scenarios**:

1. **Given** the mismatch on the existing main promotion commit, **When** this change is applied, **Then** no existing release tag or prior provenance record is moved or rewritten.
2. **Given** the next `v2.0.4` source snapshot is validated and promoted, **When** the stable PR is merged, **Then** the maintainer can create `v2.0.4` on that exact stable commit because no such tag currently exists.
3. **Given** a contributor reads the release process, **When** they prepare a later release, **Then** they bump both manifests, the backend version, and finalized bundled binaries on `dev` before candidate validation, and pass the same `vX.Y.Z` value to promotion.

## Edge Cases

- A promotion input may contain a leading `v`; the package manifests and backend use the same semantic version without that prefix.
- The two manifests may disagree even if the selected release version matches one of them; promotion must reject this state.
- The backend probe may fail, return malformed JSON, or report a different version; promotion must fail before writing.
- The release version may be valid semver but stale relative to the validated source package; it must be rejected.
- The current main provenance history contains a `v2.0.4` record, but the Git tag does not exist. This is not permission to rewrite prior commits or tags.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The forward package correction MUST set `manifest.json`, `bar-manifest.json`, and the Go backend version to `2.0.4`, then rebuild both finalized bundled executables from that source; `bin/omagen ping` MUST report `2.0.4`.
- **FR-002**: Product-documentation promotion MUST require the normalized release version (without its leading `v`) to match both plugin manifest versions and the bundled backend's reported version.
- **FR-003**: A version mismatch MUST be rejected before generated README/provenance files are written and before the workflow pushes a release branch; the error MUST identify the mismatched artifact and expected value.
- **FR-004**: Stable-main promotion verification MUST reject release provenance whose `releaseVersion` does not match both manifests and the bundled backend.
- **FR-005**: Release version changes MUST be prepared on `dev` before candidate validation. The generated release branch MUST preserve the exact validated `dev` product source and MUST only add the generated stable README and release provenance.
- **FR-006**: Existing tags and historical promotion commits MUST remain unchanged. The `v2.0.4` tag MUST only be created after a future reviewed release branch is merged to `main`, and MUST point to that exact stable commit.
- **FR-007**: Release documentation MUST state that the inspected Omarchy `4.5.0-3` `omarchy plugin update` command detects updates by fetching `origin HEAD` and comparing Git commit IDs; it MUST NOT generalize this observation to other marketplace or updater tooling.
- **FR-008**: Automated regression coverage MUST prove both the matching-version promotion path and rejection of mismatched versions before file writes, and MUST prove stable verification rejects mismatched provenance.

### Key Entities

- **Package version**: The version reported by the `pretty.omagen` manifest, `pretty.omagen.bar` manifest, backend `ping`, and bundled binaries built from the backend source.
- **Release provenance**: A generated record containing the exact validated `dev` source SHA and the release version assigned to that source snapshot.
- **Stable release tag**: The immutable Git tag created only after a reviewed promotion commit has merged to `main`.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Both plugin manifests and the bundled backend probe report `2.0.4`; the backend source rebuild and both finalized binaries pass the provenance verifier.
- **SC-002**: Promotion succeeds for `v2.0.4` when package artifacts are `2.0.4`, and rejects any mismatched release input before changing generated files or pushing a branch.
- **SC-003**: Stable promotion verification passes when provenance, manifests, and bundled backend agree and fails when any one disagrees.
- **SC-004**: Existing Git tags remain byte-for-byte at their current object IDs; no `v2.0.4` tag is created or moved by this implementation.
- **SC-005**: Release-process guidance explains source versioning, provenance validation, post-merge tagging, and the installed updater's commit-based behavior.

## Assumptions

- The source release version is stored without the leading `v` in manifests and backend output, while Git tags and release provenance use the leading `v`.
- The existing package quality gate and bundled-backend verifier remain the authority for source/binary agreement.
- The existing `main` promotion commit with `releaseVersion: v2.0.4` is historical evidence of an attempted promotion, not an existing `v2.0.4` Git tag or GitHub release.
- The installed updater behavior was inspected on Omarchy 4.5.0-3. Its current implementation is the relevant local contract for this task.

## Out of Scope

- Changing the Omarchy plugin manager or its Git-based update behavior.
- Rewriting existing `main` commits, release provenance records, or tags.
- Creating or pushing a GitHub release, stable tag, or release branch as part of this implementation task.
- Changing plugin IDs, manifests' entry points, backend protocols, or runtime behavior beyond the backend version string.
