# Implementation Plan: Release Version Consistency

**Branch**: `codex/issue-54-version-mismatch` | **Date**: 2026-12-04 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/054-release-version-consistency/spec.md`

## Summary

Prepare a forward `2.0.4` package source snapshot by synchronizing both manifests, the Go backend version, and the finalized backend binaries. Make product promotion reject a release version that does not match the source package before creating or pushing a release branch, and repeat the check in stable-main verification. Document that release version changes happen on `dev` before candidate validation, that stable tags follow the reviewed merge, and that the installed Omarchy update command uses Git commits rather than manifest versions.

## Technical Context

**Language/Version**: Go version pinned by `backend/go.mod`; Python 3.10+ for release tooling and tests.

**Primary Dependencies**: Existing Go toolchain and standard-library Python; GitHub Actions and the existing Omarchy plugin validator. No new runtime dependency.

**Storage**: Existing JSON manifests and `.github/release-provenance.json`; no new persistent schema.

**Testing**: `scripts/test-product-docs-promotion.py`, `scripts/test-product-docs-workflow.py`, `scripts/v1-check.sh`, and `scripts/verify-bundled-backend.sh` with finalized release binaries enabled.

**Target Platform**: Linux Omarchy plugin package; GitHub Actions on Ubuntu 24.04.

**Project Type**: Omarchy plugin with Go backend and Python/shell packaging and release tooling.

**Performance Goals**: No new runtime path; release validation must finish before generated files or a remote release branch are created.

**Constraints**: Preserve the exact validated `dev` source SHA; keep the generated release branch limited to stable README and provenance additions; do not mutate existing release tags or commits; do not change the Git-based Omarchy updater.

**Scale/Scope**: Two package manifests, one backend version constant, two bundled executables, the product-docs promotion workflow and verifier, release documentation, and one issue-linked specification package.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Assessment | Evidence / constraint |
| --- | --- | --- |
| I. Issue-linked, specification-first delivery | Pass | Issue #54 exists; this package defines measurable acceptance criteria. User delegated specification approval and implementation decisions. |
| II. Ownership-aware safety and recovery | Pass | No user runtime state or desktop resources are changed. The workflow only validates package files before generating docs/provenance. |
| III. Bounded architecture and compatibility | Pass | The only backend source change is the package version returned by the existing `ping` contract. Plugin IDs, manifest entry points, wire shape, and backend behavior remain unchanged. |
| IV. Testable requirements and verification | Pass | Regression tests cover matching and mismatched promotion, pre-write rejection, and stable verification. Existing package and binary provenance checks remain required. |
| V. Controlled release and human accountability | Pass | Version changes occur on `dev` before candidate validation. No release tag, branch push, or merge is performed by this implementation. Existing tags remain immutable. |
| VI. Simplicity and justified complexity | Pass | Reuse current manifests, ping probe, promotion scripts, and CI gates; add only a small shared version validator. |

No constitution violations require an exception.

## Phase 0: Research Summary

See [research.md](research.md). The installed updater is Git-SHA based; the release workflow accepts a syntactically valid but unverified version; and existing package gates already require manifest/backend consistency. The forward target is `2.0.4` because the current main provenance records `v2.0.4` and no tag with that name exists.

## Phase 1: Design and Contracts

### Data Model

See [data-model.md](data-model.md). No application data or JSON schema is added. The invariant is `manifest.version == bar-manifest.version == backend ping version == provenance.releaseVersion without the leading v`.

### Contracts

See [contracts/release-version.md](contracts/release-version.md). The promotion CLI and stable verifier reject mismatches before accepting a release snapshot. Provenance schema and updater behavior stay unchanged.

### Quickstart

See [quickstart.md](quickstart.md) for forward `2.0.4` package preparation, promotion validation, stable verification, and tag timing.

### Test Design

| Requirement | Verification |
| --- | --- |
| FR-001, SC-001 | Set both manifests and `BackendVersion` to `2.0.4`; build both final binaries and run `scripts/v1-check.sh` plus `scripts/verify-bundled-backend.sh`. |
| FR-002, FR-003, FR-008 | Extend product-promotion tests for matching `v2.0.4`, mismatched `v2.0.5`, binary mismatch, and no README/provenance write on rejection. |
| FR-004 | Extend main-promotion tests so matching provenance succeeds and a changed provenance version fails while source SHA remains valid. |
| FR-005, FR-007 | Review workflow step order and release docs; test that version validation precedes branch creation/push and that the updater description matches inspected Omarchy source. |
| FR-006, SC-004 | Confirm the existing remote tag object IDs remain unchanged and that this worktree has no new tags. |
| SC-002, SC-003, SC-005 | Run focused Python tests, `specify check`, the full local gate, and release-binary provenance verification. |

## Project Structure

### Documentation (this feature)

```text
specs/054-release-version-consistency/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/release-version.md
├── checklists/requirements.md
└── tasks.md
```

### Source Code (repository root)

```text
manifest.json
bar-manifest.json
backend/internal/cli/cli.go
bin/omagen
bin/omagen-studio
scripts/release_version.py
scripts/promote-product-docs.py
scripts/verify-main-promotion.py
scripts/test-product-docs-promotion.py
scripts/test-product-docs-workflow.py
.github/workflows/product-docs.yml
docs/development/release-process.md
```

**Structure Decision**: Keep the validator beside existing release scripts and import it from both provenance generation and stable verification. The current `v1-check.sh` continues to verify manifest and backend package alignment; the shared validator compares the promotion input/provenance to the package artifacts.

## Post-design Constitution Check

Pass. Design preserves the exact source-SHA promotion boundary and does not automate release creation or tagging. The only binary change is required to report the synchronized package version and is verified against source before handoff.

## Complexity Tracking

Not applicable; no constitution violations or new architectural layers are introduced.
