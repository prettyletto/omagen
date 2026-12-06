# Implementation Plan: Product Promotion Manual PR Handoff

**Branch**: `codex/issue-56-promotion-pr-fallback` | **Date**: 2026-12-04 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `/specs/056-promotion-pr-fallback/spec.md` for [issue #56](https://github.com/prettyletto/omagen/issues/56).

## Summary

Keep the exact-source promotion generation and push. Remove the permission and command used only to open a PR, then publish a copyable manual PR handoff in the successful run summary. Update the release guide to distinguish branch generation from PR creation. Add a dependency-free regression check to the existing documentation quality job.

## Technical Context

**Language/Version**: GitHub Actions workflow YAML, Bash runner steps, Python 3 standard library for the regression check.

**Primary Dependencies**: GitHub Actions on Ubuntu 24.04, Git, the pinned `actions/checkout` action, and GitHub's comparison page. No new dependencies.

**Storage**: Existing `.github/release-provenance.json` on the generated branch; no schema or new persistent state.

**Testing**: `scripts/test-product-docs-workflow.py`, `scripts/test-product-docs-promotion.py`, product-source and link checks, `git diff --check`, and `PATH="/usr/lib/qt6/bin:$PATH" GOCACHE=/tmp/omagen-gocache ./scripts/v1-check.sh`.

**Target Platform**: GitHub Actions dispatch workflow and maintainer PR creation in GitHub.

**Project Type**: Repository automation and release documentation.

**Performance Goals**: The handoff summary is written immediately after a successful branch push; no additional service or network request is required.

**Constraints**: Keep the repository setting that allows Actions to create/approve PRs disabled. Keep only the `contents: write` permission needed to publish the branch. Preserve exact-SHA verification, branch validation, provenance, stable CI, and human PR review/merge.

**Scale/Scope**: One release branch per dispatch input, under the existing concurrency group. The change is limited to the promotion workflow, its regression check, the existing documentation workflow job, and the release guide.

## Constitution Check

- **I. Issue-linked, specification-first delivery**: PASS. Issue #56, the linked spec package, clarification outcome, plan, tasks, and consistency analysis are present. The responsible human explicitly delegated approval of this package.
- **II. Ownership-aware safety and recovery**: PASS. No user runtime state is changed. The workflow continues to publish only its generated release branch and does not write to protected `main`.
- **III. Bounded architecture and compatibility**: PASS. No application or backend code, product manifests, branch lifecycle, or provenance schema changes.
- **IV. Testable requirements and verification**: PASS. A regression check covers the blocked PR-creation path; the existing quality job and local package gate remain in use.
- **V. Controlled release and human accountability**: PASS. PR creation and merge remain human-controlled; the exact-source stable CI checks remain required.
- **VI. Simplicity and justified complexity**: PASS. The change removes the blocked operation and prints instructions; it adds no credential, dependency, workflow, or repository setting.

## Project Structure

### Documentation (this feature)

```text
specs/056-promotion-pr-fallback/
├── spec.md
├── clarifications.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
└── tasks.md
```

### Source Code (repository root)

```text
.github/workflows/product-docs.yml  # Generate branch, then report manual PR handoff
.github/workflows/quality.yml       # Run workflow-contract regression check in docs job
scripts/test-product-docs-workflow.py

docs/development/release-process.md # Document manual PR creation after dispatch
```

**Structure Decision**: Reuse the current promotion and documentation quality workflows. Add one standard-library regression script and update the existing release guide; do not add another workflow, credentials, or application code.

## Test Design

- **Successful handoff contract**: verify the workflow retains exact-source checks and pushes `HEAD:$RELEASE_BRANCH`, then writes the branch, source SHA, `main` target, comparison URL, PR title, and full body to the run summary.
- **No PR authority**: verify the promotion workflow has no `pull-requests: write`, `GH_TOKEN`, or `gh pr create` step.
- **Negative path**: verify branch creation/push failures remain hard failures because the handoff step is downstream and is not marked `continue-on-error`.
- **Stable boundary**: preserve the existing stable CI provenance and README projection steps; do not alter their implementation.
- **Documentation and package**: run the product-source/link checks and full repository gate. On this `dev` checkout, the gate runs `--check-source` and the projection fixture; the stable-only `--check` must not be run against the developer README.
- **Live validation**: a hosted workflow dispatch and manual PR creation are not run locally; the run summary contract is covered statically and its URL/body are inspected in the diff.

## Complexity Tracking

No constitution violations or additional complexity are introduced.
