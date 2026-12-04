# Implementation Plan: Repository Health Evidence Refresh

**Branch**: `codex/issue-48-doc-health-refresh` | **Date**: 2026-12-04 | **Spec**: [spec.md](spec.md)

**Input**: [Issue #48](https://github.com/prettyletto/omagen/issues/48) and the current health audit at `docs/development/architecture-health.md`.

## Summary

Refresh the health audit against the selected `origin/dev` snapshot `6fba1a54d8cbec0b8cc1a1322ccc7eb84c923936`. Correct stale QML test/CI, plan-index, shader-provenance, and safety-follow-up claims; date the current architecture size warnings; remove old coverage percentages from the current snapshot; and correct one test comment that incorrectly says the open #59 behavior is already implemented. The two plan indexes already agree that no active plans are listed, so they are evidence sources and need no change.

## Technical Context

**Language/Version**: Markdown; one existing Go test comment only, with no executable Go changes.

**Primary Dependencies**: Current repository source, Spec Kit 1.4.5 artifacts, GitHub issues #46, #47, #48, and #59, and checked-in CI workflow definitions.

**Storage**: Markdown files in Git; no product or application data is added.

**Testing**: `scripts/architecture-check.sh`, `python3 scripts/check-doc-links.py`, `git diff --check`, and `GOCACHE=/tmp/omagen-gocache go test ./internal/session` for the corrected test comment.

**Target Platform**: Omagen repository contributors using the current `dev` source.

**Project Type**: Repository documentation and issue/spec traceability.

**Performance Goals**: Not applicable.

**Constraints**: No runtime behavior, release workflow, plan-index entries, issue status, or safety policy may change. Claims are scoped to the recorded baseline and must not imply hosted job pass/fail without run evidence.

**Scale/Scope**: One developer health guide, one test comment, the issue #48 body, and a single issue-linked specification package. `docs/README.md` and `docs/plans/README.md` are read-only comparators because their current statements agree.

## Constitution Check

| Principle | Assessment | Evidence / constraint |
| --- | --- | --- |
| Issue-linked, specification-first delivery | Pass | Issue #48, this package, and delegated approval are recorded before implementation. |
| Ownership-aware safety and recovery | Pass | The guide preserves the pending #59 safety behavior and links it to approved policy #47; no lifecycle behavior changes. |
| Bounded architecture and compatibility | Pass | Only documentation and a test comment change; no Go/QML behavior or protocol changes. |
| Testable requirements and verification | Pass | Document claims map to exact files, counts, issue states, and existing checks. |
| Controlled release and human accountability | Pass | No tags, branches outside this issue branch, release workflow, or merges are changed. |
| Simplicity and justified complexity | Pass | No new tools, abstractions, or CI infrastructure are introduced. |

No constitutional exception is required.

## Phase 0: Research Summary

See [research.md](research.md). It captures current source, workflow, plan-index, issue, and specification evidence; distinguishes completed, partial, remaining, and uncertain findings; and identifies which August audit measurements are retained only as history.

## Phase 1: Design and Contracts

### Data Model

See [data-model.md](data-model.md). The health guide uses a lightweight documentation record for each finding: category, status, evidence, and follow-up reference. No product entity or storage schema changes.

### Contracts

No external API, package, or runtime contract changes are planned. The guide's traceability contract is that a remaining safety/policy behavior finding links to its current issue and approved specification, and says when implementation is pending.

### Quickstart

See [quickstart.md](quickstart.md) for the evidence sources and focused validation commands.

## Project Structure

### Documentation (this feature)

```text
specs/048-doc-health-refresh/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── tasks.md
└── checklists/requirements.md
```

### Source and evidence

```text
docs/development/architecture-health.md  # refreshed evidence and status matrix
backend/internal/session/active_store_test.go  # correct a stale non-behavioral comment
.github/workflows/quality.yml            # read-only CI evidence
scripts/v1-check.sh                       # read-only local-gate evidence
docs/README.md                            # read-only plan-index comparator
docs/plans/README.md                      # read-only plan-index comparator
```

**Structure Decision**: Keep the refresh in the existing health guide and preserve the canonical docs and issue routing. Do not create an active plan or change the plan indexes because both current indexes correctly report none. Do not promote exploratory architecture opportunities to approved implementation work.

## Findings to Publish

- Current QML snapshot: 11 test files; hosted `quality.yml` runs them under Xvfb on `dev`/`main`, while local `v1-check.sh` runs `qmllint` syntax checks only.
- Plan status: `docs/README.md` and `docs/plans/README.md` both report no active plans; the current `docs/plans/` tree contains only index/archive README files.
- Demo ownership: code and regression coverage are on this baseline from `bed2993`, with approved spec #046; GitHub issue #46 remains open, so the guide must distinguish source completion from tracker state.
- Preview timing: commit `0922370` changed a timing-sensitive test only; classify the August observation as historical test timing evidence, not a proven product defect.
- Missing marker: issue #47 and ADR-0007 establish approved policy, but #59 behavior remains open and absent from current source. Link #59 plus the approved #47 policy package and state that the implementation-specific spec is still required.
- Shader artifacts: the current SHA lock and verifier protect source/QSB pair integrity; the actual qsb compiler version/rebuild recipe remains unspecified.
- Current architecture check: 3 size warnings (2,091, 1,095, and 842 lines); August coverage percentages are removed from current status because no new coverage measurement is planned.

## Constitution Re-check

The implementation remains documentation-only apart from correcting a test comment that falsely claims the linked open issue has already implemented orphan recovery. No application behavior, CI, package, plan-index, or issue state is changed. All safety status wording is evidence-based and preserves the approved #47 policy while #59 remains pending.

## Implementation Strategy

1. Add the evidence date, baseline SHA, and a status matrix to the health guide.
2. Update stale cleanup, shader, architecture-opportunity, safety, validation, coverage, size-warning, and documentation-backlog sections.
3. Correct the misleading #59 comment in the session marker unit test without changing the test or behavior.
4. Update issue #48 with the specification path and delegated approval decision before the first implementation edit.
5. Run the documentation/context checks and focused session-package test; record the limits of validation in the handoff.
