# Tasks: Release Version Consistency

**Input**: Design documents in this directory (`spec.md`, `plan.md`, `research.md`, `data-model.md`, `contracts/release-version.md`, `quickstart.md`).

**Tests**: Required by FR-008 and the repository constitution. Promotion and stable-verification regression tests must cover matching and mismatched artifact versions, including rejection before writes.

**Organization**: User Story 1 establishes the forward package version. User Story 2 enforces it through promotion and stable verification. User Story 3 documents the process and corrects the issue’s updater premise.

## Phase 1: Setup

No new dependency or environment setup is required. The issue branch starts at the latest `origin/dev` SHA, `656a18c3e74d5b70558466f14cc0469da57dbb12`.

## Phase 2: User Story 1 — Prepare a coherent package release (Priority: P1)

**Goal**: Set the forward package version to `2.0.4` across manifests, backend source, and finalized binaries.

**Independent Test**: Both manifests report `2.0.4`, `bin/omagen ping` reports `2.0.4`, and the deterministic bundled-backend verifier passes for both binaries.

### Tests for User Story 1

- [x] T001 [US1] Extend `scripts/test-product-docs-promotion.py` with temporary package fixtures and a fake `bin/omagen ping` command. Cover matching `v2.0.4`, a mismatched manifest, a mismatched binary response, and preservation of README/provenance files when promotion validation fails (FR-002, FR-003, FR-008, SC-002).

### Implementation for User Story 1

- [x] T002 [US1] Add shared `scripts/release_version.py` validation for the `v`-prefixed release input, both manifest versions, and the packaged backend ping response, with artifact-specific mismatch errors (FR-002, FR-003, SC-002).
- [x] T003 [US1] Set `manifest.json`, `bar-manifest.json`, and `backend/internal/cli/cli.go`'s `BackendVersion` to `2.0.4` (FR-001).
- [x] T004 [US1] Build finalized `bin/omagen` and `bin/omagen-studio` with `scripts/build-backend.sh --release`, then run `scripts/verify-bundled-backend.sh` (FR-001, SC-001).

**Checkpoint**: The forward package artifacts consistently report `2.0.4` and the bundled executables match backend source.

## Phase 3: User Story 2 — Promote only the version that was validated (Priority: P1)

**Goal**: Reject a mismatched promotion input before branch creation or file mutation and enforce the same invariant on stable-main PRs.

**Independent Test**: A `v2.0.4` promotion succeeds against a `2.0.4` package, a mismatched value is rejected without touching generated files, and the main verifier rejects altered provenance.

### Tests for User Story 2

- [x] T005 [US2] Extend `scripts/test-product-docs-promotion.py` to prove `scripts/verify-main-promotion.py` rejects mismatched provenance while still accepting matching provenance with a valid source SHA (FR-004, FR-008).
- [x] T006 [US2] Extend `scripts/test-product-docs-workflow.py` to assert that package-version validation runs before release-branch creation and push (FR-003, FR-005, SC-002).

### Implementation for User Story 2

- [x] T007 [US2] Add `--check-release-version` to `scripts/promote-product-docs.py` and validate release input before writing README or provenance when `--write` includes source provenance (FR-002, FR-003, SC-002).
- [x] T008 [US2] Update `.github/workflows/product-docs.yml` to validate the version against the exact checked-out `dev` package before creating the release branch; keep generated branch staging limited to `README.md` and `.github/release-provenance.json` (FR-003, FR-005, SC-002).
- [x] T009 [US2] Update `scripts/verify-main-promotion.py` to validate provenance version against both manifests and the bundled backend while preserving source-SHA and ancestry checks (FR-004, SC-003).

**Checkpoint**: The product-docs promotion cannot write or push a release branch with mismatched version metadata, and main CI rejects mismatched provenance.

## Phase 4: User Story 3 — Preserve release history and update expectations (Priority: P2)

**Goal**: Make forward versioning and update behavior clear without rewriting historical releases.

**Independent Test**: Release documentation specifies the exact version sequence and the installed updater behavior accurately; tag and provenance history remain unchanged.

### Implementation for User Story 3

- [x] T010 [US3] Update `docs/development/release-process.md` with the version-on-dev-before-candidate rule, synchronized artifact invariant, version validation, post-merge tagging step, and Git-SHA-based updater behavior (FR-005 through FR-007, SC-005).
- [x] T011 [US3] Update GitHub issue #54 with the specification path, the corrected updater finding, and the forward `2.0.4` package/tag plan; do not edit past release commits or tags (FR-006, FR-007).

**Checkpoint**: Contributors can prepare a version-consistent release and the issue no longer claims that manifest versions drive Omarchy plugin update checks.

## Phase 5: Polish & Cross-Cutting Concerns

- [x] T012 Run `python3 scripts/test-product-docs-promotion.py`, `python3 scripts/test-product-docs-workflow.py`, and `specify check`; complete the spec-to-plan-to-task consistency review and record package approval (FR-008).
- [x] T013 Run `PATH=/usr/lib/qt6/bin:$PATH GOCACHE=/tmp/omagen-gocache OMAGEN_VERIFY_RELEASE_BINARIES=1 ./scripts/v1-check.sh` and `scripts/verify-bundled-backend.sh`; inspect the remote tag object IDs and ensure no tag or release branch was created by this task (SC-001, SC-002, SC-003, SC-004, SC-005).

## Dependencies & Execution Order

- **User Story 1** precedes User Story 2 because promotion validation needs the actual package version and binary.
- **Tests before implementation**: T001 precedes T002; T005/T006 precede T007–T009.
- **Version artifacts**: T003 follows the shared validator and package fixtures; T004 follows T003 because the final binaries include the version constant.
- **User Story 3** documentation and issue update follow the technical decision and can proceed after the test/guard design is stable.
- **Polish** depends on all implementation and documentation tasks.
- Existing tags and historical provenance records are not task targets.

## Implementation Strategy

1. Add failing promotion and verification regression coverage.
2. Implement shared version validation and enforce it in promotion and stable verification.
3. Set the forward package version to `2.0.4` on this issue branch and regenerate finalized binaries.
4. Update release documentation and issue text, preserving old tags and promotion records.
5. Run focused checks, the full local gate, and binary provenance verification.

## Notes

- `[P]` is intentionally omitted because the test, validator, workflow, and release docs have sequential dependencies.
- Do not create a GitHub release or tag; the tag belongs on a future reviewed `main` commit after the release PR is merged.
