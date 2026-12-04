# Feature Specification: Repository Health Evidence Refresh

**Feature Branch**: `codex/issue-48-doc-health-refresh`

**GitHub Issue**: [#48 — Reconcile architecture-health audit and plans index](https://github.com/prettyletto/omagen/issues/48)

**Created**: 2026-12-04

**Status**: Approved for implementation on 2026-12-04 under the user's delegated decisions and approvals, after consistency review and issue #48 update.

**Input**: User request to revalidate the repository health audit and documentation index against the latest hosted `dev` baseline, classify prior claims, distinguish QML CI from the local gate, and keep safety findings traceable.

## User Scenarios & Testing

### User Story 1 — Read a trustworthy repository health snapshot (Priority: P1)

A contributor consulting the architecture-health guide can distinguish current repository facts from the August audit history and can see the evidence and status behind each prior conclusion.

**Why this priority**: Outdated audit claims can misroute engineering work and obscure current safety follow-ups.

**Independent Test**: Review the refreshed guide against the selected `origin/dev` commit; every earlier cleanup, architecture, test, validation, and safety claim has a status and supporting evidence or is labeled historical/uncertain.

**Acceptance Scenarios**:

1. **Given** the latest fetched `origin/dev` snapshot, **When** a contributor reads the guide, **Then** its evidence date and full baseline SHA are visible.
2. **Given** a finding from the 2026-08-31 audit, **When** its status is reviewed, **Then** it is labeled resolved, remaining, or uncertain with current evidence, and the wording does not overstate what that evidence proves.

### User Story 2 — Understand QML validation and plan status (Priority: P1)

A contributor can tell which QML checks run in hosted CI, which checks the local package gate runs, and whether any plans are currently active.

**Why this priority**: The existing issue evidence conflicts with current workflow and index files, creating false expectations about validation and planned work.

**Independent Test**: Compare the guide with `quality.yml`, `v1-check.sh`, the current QML test-file list, `docs/README.md`, and `docs/plans/README.md` at the selected baseline.

**Acceptance Scenarios**:

1. **Given** the current hosted workflow, **When** QML coverage is described, **Then** behavior tests and local syntax lint are identified separately, with the snapshot's test-file count.
2. **Given** the current docs indexes, **When** plan status is described, **Then** the root docs index and plans index agree that no active plans are listed.

### User Story 3 — Find the correct owner for remaining safety work (Priority: P1)

A maintainer reviewing safety and lifecycle notes can find the current implementation status, the tracking issue, and the approved policy specification without confusing policy decisions with unimplemented behavior.

**Why this priority**: Recovery and ownership risks need an accurate implementation boundary and must remain linked to their approved requirements.

**Independent Test**: Review each safety/lifecycle finding against the current source, GitHub issue state, approved specification, and any relevant decision record.

**Acceptance Scenarios**:

1. **Given** a resolved safety finding, **When** the guide describes it, **Then** it cites current implementation evidence and does not imply the GitHub issue is closed if it remains open.
2. **Given** a remaining policy-backed behavior change, **When** the guide describes it, **Then** it links the open implementation issue and the approved policy spec, and states that behavior implementation is still pending.

## Edge Cases

- If the working tree is checked out at a commit other than the selected `origin/dev` snapshot, the guide must identify the evidence as belonging to its recorded SHA rather than implying it is live for all future commits.
- If a historical measurement is not rerun, it must be labeled historical or removed from the current snapshot.
- If source, workflow, and issue status disagree, the guide must state the distinction and avoid treating repository code as proof that an issue was administratively closed.
- If a risk has no approved behavior specification, it must not be presented as approved implementation work.

## Requirements

### Functional Requirements

- **FR-001**: The repository health guide MUST record the evidence date and full selected `origin/dev` commit SHA.
- **FR-002**: Each previously recorded cleanup, architecture opportunity, validation claim, and safety/lifecycle finding MUST be classified as resolved, remaining, or uncertain, with evidence appropriate to that classification.
- **FR-003**: QML validation MUST distinguish the hosted QML behavior-test job from the local `v1-check` syntax-lint step and MUST report the QML test-file count measured at the selected baseline.
- **FR-004**: The health guide MUST describe plan status consistently with `docs/README.md` and `docs/plans/README.md`; it MUST not invent active plans when none are listed.
- **FR-005**: Historical test outcomes and coverage measurements MUST be labeled with their historical date or removed from the current validation snapshot; no unrun checks may be presented as current.
- **FR-006**: Every remaining safety or policy behavior finding MUST link to its tracking issue and approved specification, and MUST distinguish a policy decision from pending implementation.
- **FR-007**: Current architecture-size metrics MUST be refreshed from the repository checker and dated; old coverage percentages MUST not be presented as current without a new measurement.
- **FR-008**: Completed developer-documentation backlog items MUST be marked resolved or removed, while remaining items MUST say what evidence or work is still missing.
- **FR-009**: The change MUST preserve application behavior. A stale test comment may be corrected only when it materially misstates the status of a safety behavior tracked by an issue.
- **FR-010**: GitHub issue #48 MUST link this approved specification and record the delegated approval before implementation; its completion update MUST summarize the evidence and checks without changing unrelated issue state.

### Key Entities

- **Audit finding**: A cleanup, architecture, validation, safety, or documentation claim from the prior health audit, with a current status and evidence reference.
- **Evidence snapshot**: The date and exact repository commit against which current counts, workflow behavior, and source claims were checked.
- **Follow-up reference**: A GitHub issue and approved specification that together define ownership and requirements for remaining safety or policy work.

## Success Criteria

### Measurable Outcomes

- **SC-001**: The guide records the full selected `origin/dev` SHA and evidence date.
- **SC-002**: Every status-bearing finding in the guide has one of the three defined statuses and a direct evidence reference or an explicit historical/uncertain label.
- **SC-003**: The guide reports the measured QML file count and accurately distinguishes hosted behavior tests from local syntax lint.
- **SC-004**: The guide, root documentation index, and plans index make the same active-plan claim.
- **SC-005**: Every remaining safety/policy behavior finding links to both its issue and approved specification; any behavior still pending is stated as pending.
- **SC-006**: Documentation link and architecture/context checks pass after the refresh.
- **SC-007**: Issue #48 links the approved specification before implementation and records completion evidence after validation.

## Assumptions

- The latest fetched `origin/dev` commit at work start is the evidence baseline for this refresh.
- Documentation-only validation is sufficient for the guide; full historical Go, coverage, and QML test results are not implicitly rerun.
- Issue #45 Spec Kit adoption is complete on `dev`, so the native issue-linked specification and approval workflow applies.
- The delegated approval permits specification review and implementation of this issue without another permission request.
