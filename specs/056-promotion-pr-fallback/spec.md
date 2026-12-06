# Feature Specification: Product Promotion Manual PR Handoff

**Feature Branch**: `codex/issue-56-promotion-pr-fallback`

**Created**: 2026-12-04

**Status**: Approved

**Input**: [Engineering issue #56](https://github.com/prettyletto/omagen/issues/56) and the user's explicit direction to keep Actions PR-creation capability disabled, generate the release branch successfully, and instruct the maintainer to open the PR manually.

## Scope

Included: generating the exact-source `release/*` branch and provenance, reporting a clear manual PR handoff, and correcting the release process guide.

Excluded: enabling Actions to create or approve PRs, granting PR-write permissions, automatic PR creation or merge, changes to branch protection or source verification, and manifest-version promotion work tracked by issue #54.

## Clarifications

### Session 2026-12-04

- No material clarification was needed. The user explicitly selected manual PR creation and prohibited enabling the repository Actions capability that creates or approves PRs.

## User Scenarios & Testing

### User Story 1 - Generate a reviewable release branch (Priority: P1)

As the release maintainer, I want a valid promotion request to generate and publish its exact-source release branch successfully, so that the automation completes even when it cannot open a pull request.

**Why this priority**: The generated branch and provenance are the product of the dispatch. A failed workflow after publishing them misreports the outcome and obscures the next action.

**Independent Test**: Run the documented source and projection checks against a valid source snapshot and confirm the resulting branch is published while the workflow run succeeds without PR-creation permission.

**Acceptance Scenarios**:

1. **Given** valid promotion inputs and a current `dev` source SHA, **When** branch generation, projection validation, link validation, commit, and push succeed, **Then** the promotion run succeeds without opening a pull request.
2. **Given** source validation, generation, projection validation, link validation, commit, or push fails, **When** the promotion runs, **Then** the run fails and does not report a successful handoff.

---

### User Story 2 - Open a traceable PR from the generated branch (Priority: P1)

As the release maintainer, I want the successful run to tell me exactly which branch to compare with `main` and provide the review text, so that I can open the required human-reviewed promotion PR without reconstructing release details.

**Why this priority**: The release still needs the existing PR review boundary and exact-source provenance checks after automation hands off branch creation.

**Independent Test**: Review a successful run summary and verify it contains the release branch, full source SHA, `main` as target, a direct comparison link, a suggested PR title, and a complete PR body.

**Acceptance Scenarios**:

1. **Given** a successful release-branch push, **When** the maintainer views the workflow summary, **Then** it identifies the release branch, exact source SHA, target branch `main`, comparison link, suggested title, and review body.
2. **Given** a maintainer opens a PR from the generated branch to `main`, **When** stable validation runs, **Then** existing provenance, product projection, documentation, package, and marketplace checks remain in force.

---

### Edge Cases

- If `dev` has moved from the submitted full SHA, source verification fails before release generation and the run does not report a successful handoff.
- If the requested release branch already exists, branch creation fails clearly; the workflow does not reuse or overwrite it.
- If branch validation or push fails, no successful handoff summary is emitted.
- If the comparison URL cannot be opened automatically, the summary still provides the exact head and base branch names and the PR title/body for manual creation.

## Requirements

### Functional Requirements

- **FR-001**: A valid promotion request MUST generate the release branch from the exact submitted `dev` source SHA and preserve the generated provenance record.
- **FR-002**: Successful release-branch generation MUST be reported as a successful run without requiring the repository setting that allows Actions to create or approve pull requests.
- **FR-003**: The successful handoff MUST identify the full source SHA, release branch, target branch `main`, and a direct path to open the comparison for a PR.
- **FR-004**: The handoff MUST provide a suggested PR title and review body that state the source SHA and the required review and validation expectations.
- **FR-005**: A failure during source verification, generation, validation, commit, or push MUST remain a failed run and MUST NOT be described as a successful promotion handoff.
- **FR-006**: The release process documentation MUST describe branch generation and manual PR creation as separate steps.
- **FR-007**: The protected `nightly → dev → release/* → main` lifecycle, exact-source provenance policy, and human review/merge boundary MUST remain in force.
- **FR-008**: The workflow MUST NOT request Actions PR-creation/approval authority or create/merge the stable PR automatically.

### Key Entities

- **Promotion request**: The maintainer's selected full `dev` source SHA, release version, and new `release/*` branch name.
- **Promotion branch**: The generated branch containing the exact source snapshot, stable README projection, and provenance record.
- **Manual PR handoff**: The successful-run instructions that connect the generated branch and source SHA to a human-created PR targeting `main`.

## Success Criteria

### Measurable Outcomes

- **SC-001**: 100% of dispatches that complete source verification, generation, validation, commit, and push finish with a successful workflow result even when automatic PR creation is unavailable.
- **SC-002**: Every successful handoff contains all six required operator details: branch, full source SHA, base branch, comparison link, suggested title, and review body.
- **SC-003**: 0 permissions or steps exist for automated PR creation, PR approval, or PR merging in the promotion workflow.
- **SC-004**: 100% of manually opened promotion PRs continue to be checked against recorded source provenance by stable CI.
- **SC-005**: A release branch failure cannot produce a successful workflow result or a success-labeled handoff.

## Assumptions

- The repository Actions setting that enables creating and approving pull requests remains disabled.
- The operator can create a PR through the GitHub comparison page or CLI after branch generation.
- The workflow retains the contents permission needed to publish the generated branch.
- Exact-source verification, generated documentation projection, branch naming, and stable CI are existing contracts and are not being redesigned.

## Approval Record

The responsible human engineer explicitly delegated issue creation, specification decisions, approval, implementation, and verification to the agent for this task. The package was approved under that delegation on 2026-12-04.
