# Feature Specification: GitHub Spec Kit Adoption and Issue Traceability

**Feature Branch**: `codex/issue-45-spec-kit-adoption`

**GitHub Issue**: [#45 — Adopt GitHub Spec Kit for Codex and issue traceability](https://github.com/prettyletto/omagen/issues/45)

**Created**: 2026-11-29

**Status**: Approved for implementation on 2026-11-30 through the user's `$speckit-implement` invocation.

**Approved scope amendment**: Correct `docs/development.md` to state the generated `release/*` step in the existing promotion lifecycle. The responsible engineer approved the amended package on 2026-11-30.

**Input**: User direction for Omagen repository reconciliation, GitHub engineering organization, and Spec Kit adoption in issue #45.

## Clarifications

### Session 2026-11-30

- Q: Where should issue branches start and where should their pull requests target? → A: Feature branches start from `origin/dev` and target `dev`; work-in-progress intended for a later main release starts from `origin/nightly` and targets `nightly`, then follows the existing `nightly` → `dev` → `release/*` → `main` lifecycle.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Start Engineering Work from a Tracked Issue (Priority: P1)

An Omagen contributor records planned work in GitHub Issues, then creates a dedicated development branch when implementation work begins. The issue and branch identify the same change.

**Why this priority**: A stable issue identity is the entry point for branch, specification, approval, and pull request traceability.

**Independent Test**: Review a feature and a main-bound work-in-progress issue and verify each issue predates its branch, each branch uses the correct source and pull request target, and issue, branch, specification, and pull request share the same issue number. The WIP issue records why it is not ready for `dev` and its completion or promotion criteria.

**Acceptance Scenarios**:

1. **Given** a planned engineering change without a GitHub issue, **When** work is prepared, **Then** an issue records the problem, evidence, scope, testable acceptance criteria, and verification approach before a development branch is created. (FR-001)
2. **Given** a feature issue is entering implementation, **When** the contributor begins work, **Then** one dedicated branch is created from `origin/dev` and its pull request targets `dev`, and no inactive branches are created for other backlog items. (FR-002)
3. **Given** an issue records work-in-progress intended for a later main release and explains why it is not ready for `dev`, **When** the contributor begins work, **Then** one dedicated branch is created from `origin/nightly` and its pull request targets `nightly`; later promotion follows `nightly` → `dev` → `release/*` → `main`. (FR-002, FR-013)
4. **Given** an issue is review-only and has not entered implementation, **When** the review is performed, **Then** no development branch is created solely to reserve the work. (FR-002)
5. **Given** a contributor opens the engineering issue form, **When** they submit a planned change, **Then** the form captures problem, evidence, scope, testable acceptance criteria, verification approach, feature or main-bound WIP type, priority, dependencies, suggested labels, milestone, a specification path/URL field completed after the spec is created, and the Definition of Ready checklist for later review. Main-bound WIP submissions also capture why they are not ready for `dev` and their completion or promotion criteria. (FR-001, FR-010, FR-012, FR-017)

### User Story 2 - Prepare and Approve the Change Before Coding (Priority: P1)

The contributor and responsible engineer use the issue-linked specification, clarification, plan, task list, and consistency review to agree on what will change before implementation begins.

**Why this priority**: The approved specification must remain the requirements authority, and the human approval gate prevents implementation from making unreviewed product or architecture decisions.

**Independent Test**: Inspect an issue that is ready for implementation and confirm that its linked feature artifacts resolve the stated requirements, that critical consistency findings are closed, and that explicit human approval predates the first implementation change.

**Acceptance Scenarios**:

1. **Given** a started issue branch, **When** requirements are prepared, **Then** the issue links to a feature specification that links back to the same issue and defines testable scope, exclusions, and acceptance scenarios. (FR-003, FR-004)
2. **Given** a draft specification, **When** clarification is complete, **Then** all material questions have answers in the specification or the artifact explicitly records that no material clarification is needed. (FR-005)
3. **Given** clarified requirements, **When** planning is completed, **Then** the technical plan and task list identify repository boundaries, dependencies, and applicable existing quality gates. (FR-006)
4. **Given** completed plan and tasks, **When** consistency is analyzed, **Then** any unresolved critical finding blocks implementation readiness. (FR-007)
5. **Given** a ready specification package, **When** the responsible engineer reviews it, **Then** implementation remains paused until that engineer explicitly approves the package. (FR-008)
6. **Given** the repository is open in Codex, **When** a contributor starts the SDD workflow, **Then** Codex exposes the installed native Spec Kit skills and the pinned CLI reports the adopted stable version. (FR-015, FR-016)

### User Story 3 - Implement and Review Without Losing Existing Contracts (Priority: P2)

After approval, the contributor implements only the agreed requirements, runs the applicable existing validation gates, and submits a pull request that preserves traceability and release controls.

**Why this priority**: Spec Kit must fit the current repository workflow without weakening its ownership rules, branch lifecycle, or release checks.

**Independent Test**: Review a completed pull request and confirm its implementation matches the approved specification, required quality gates have evidence, and the pull request links its issue and specification.

**Acceptance Scenarios**:

1. **Given** implementation reveals a requirement mismatch, **When** the mismatch is identified, **Then** work pauses until the specification is updated and reapproved. (FR-009)
2. **Given** an approved change, **When** a pull request is opened, **Then** it links the issue and specification, reports validation results, and identifies any approved scope changes. (FR-011)
3. **Given** a contributor reviews the issue and pull request forms, **When** they decide whether work can start or finish, **Then** the issue form presents the Definition of Ready checklist and the pull request form presents the Definition of Done checklist. (FR-010, FR-011, FR-012)
4. **Given** the adoption is installed, **When** the repository's normal validation and release workflows run, **Then** their existing checks and the `nightly → dev → release/* → main` lifecycle remain in force without new CI infrastructure. (FR-013)

### Edge Cases

- A small, low-risk change still has an issue and follows the gates, but may use a shorter specification and plan proportional to its risk.
- If no material clarification questions exist, the contributor records that result before planning rather than silently skipping clarification.
- If current code or architecture documentation conflicts with an approved requirement, the conflict and compatibility impact are recorded; implementation waits for an approved resolution.
- Multiple issues can be active at once. Each feature directory uses its issue number as a zero-padded three-digit prefix to avoid collisions between branches created from the same baseline.
- An issue MUST NOT select the main-bound WIP route for convenience alone. It must identify the intended main release, why the work is not ready for `dev`, and completion or promotion criteria. It still reaches `main` through `dev` and the generated release process.
- Release promotion work follows the repository's generated `release/*` branch and provenance process; feature branch conventions do not replace that process.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Every planned engineering change MUST have a GitHub issue with a clear problem statement, supporting evidence, scope, testable acceptance criteria, verification approach, priority, dependencies, suggested labels, and milestone before work begins.
- **FR-002**: An implementation branch MUST be created only when its issue enters implementation and MUST be dedicated to that issue. Feature branches start from `origin/dev` and target `dev`. Work-in-progress intended for a later main release starts from `origin/nightly` and targets `nightly`; its issue MUST state that it is main-bound WIP, why it is not ready for `dev`, and its completion or promotion criteria. Review-only backlog work MUST NOT receive a reserved development branch.
- **FR-003**: Before implementation, each engineering issue MUST link to a feature specification and the associated clarification, technical plan, tasks, and consistency analysis.
- **FR-004**: The feature specification MUST identify its GitHub issue, and its requirements, exclusions, and acceptance scenarios MUST be traceable to that issue.
- **FR-005**: Clarification MUST occur before planning. The specification MUST contain answers to material clarification questions or explicitly record that no material clarification is needed.
- **FR-006**: The technical plan and task list MUST state relevant architecture boundaries, dependencies, and existing validation gates for the change.
- **FR-007**: Consistency analysis MUST be completed before the approval gate. An unresolved critical conflict or missing requirement coverage MUST block implementation.
- **FR-008**: A responsible human engineer MUST explicitly approve the specification package before implementation begins. Spec Kit MUST NOT automatically implement, commit, merge, delete branches, or rewrite history.
- **FR-009**: The approved specification MUST remain the source of requirements. Any required change in scope or expected behavior MUST be recorded in the specification and reapproved before the implementation continues.
- **FR-010**: The engineering issue template MUST capture problem, evidence, scope, testable acceptance criteria, a verification approach, feature or main-bound WIP type, priority, dependencies, suggested labels, milestone, a specification path/URL field completed after the specification is created, and a Definition of Ready checklist. Main-bound WIP MUST also record why it is not ready for `dev` and its completion or promotion criteria.
- **FR-011**: The pull request template MUST capture the issue and specification links, scope delivered, completed tasks, validation evidence, approved specification changes, and a Definition of Done checklist.
- **FR-012**: The issue and pull request guidance MUST include a Definition of Ready and Definition of Done that reflect the approval and validation gates in this specification.
- **FR-013**: The adoption MUST preserve the documented `nightly → dev → release/* → main` lifecycle, current CI and repository quality gates, bundled-backend provenance validation, and explicit human control over merges and branch deletion.
- **FR-018**: The development guide MUST describe the generated `release/*` branch between validated `dev` and `main`, consistent with the existing release process.
- **FR-014**: The adoption MUST NOT change Omagen application behavior or add CI, testing, or workflow infrastructure without a demonstrated requirement that existing controls cannot meet.
- **FR-015**: Codex MUST be able to discover the native Spec Kit skills required for constitution, specification, clarification, planning, tasks, consistency analysis, and gated implementation.
- **FR-016**: The repository MUST record the exact stable Spec Kit release used for initialization, and the installed CLI version and Codex integration MUST be verifiable by maintainers.
- **FR-017**: The constitution and workflow MUST require testable acceptance criteria, regression tests for bug fixes, and behavioral tests for new or changed behavior. If automated verification is not feasible, the approved plan MUST document the reason and an alternative verification method before implementation.

### Key Entities *(include if feature involves data)*

- **Engineering Issue**: The GitHub record for one planned change; it carries the problem, evidence, scope, testable acceptance criteria, verification approach, feature or main-bound WIP type, priority, dependencies, labels, milestone, and links to its specification and pull request. Main-bound WIP issues also state why they are not ready for `dev` and their completion or promotion criteria.
- **Feature Specification Package**: A uniquely named set of issue-linked requirements and decisions, including specification, clarification outcome, plan, tasks, and consistency analysis.
- **Development Branch**: The issue-specific implementation workspace created when work begins; feature work uses `origin/dev` and targets `dev`, while main-bound work-in-progress uses `origin/nightly` and targets `nightly` before following the existing promotion lifecycle.
- **Human Approval Record**: Evidence that the responsible engineer approved the reviewed specification package before implementation.
- **Pull Request**: The review record that links the issue and specification to the delivered changes and validation evidence.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 100% of planned AI-assisted changes include navigable records connecting the problem, approved requirements, design and tasks, human approval, validation evidence, and delivered change.
- **SC-002**: 100% of implementation work begins only after the specification, clarification outcome, plan, task list, consistency analysis, and explicit human approval are available.
- **SC-003**: A reviewer can trace each delivered change through its requirements, tasks, approval, and validation evidence without relying on undocumented chat history.
- **SC-004**: The existing release workflow and required quality checks remain unchanged and pass on the adoption pull request's target branch.
- **SC-005**: No application behavior, release automation, protected branch policy, or history is changed by the adoption unless a separately approved requirement specifically calls for that change.
- **SC-006**: Codex exposes all native Spec Kit workflow skills, and the installed CLI reports the exact version recorded by the repository.
- **SC-007**: 100% of issue acceptance criteria are objectively verifiable and have a stated test or verification approach before implementation approval.
- **SC-008**: Every main-bound WIP issue states why the work is not ready for `dev` and its completion or promotion criteria.

## Assumptions

- GitHub Issues for `prettyletto/omagen` remain the engineering issue tracker.
- Feature branches start from `origin/dev` and target `dev`. Work-in-progress intended for a later main release starts from `origin/nightly` and targets `nightly`, then follows the documented lifecycle through `dev` and generated `release/*` branches. The issue records why it is not ready for `dev` and its completion or promotion criteria.
- New feature directories use the three-digit, zero-padded GitHub issue number followed by a short slug, such as `specs/045-spec-kit-adoption/`.
- The current stable Spec Kit release and exact installation method are documented in the implementation plan, based on the official project documentation available during adoption.
- Existing domain recipes, `AGENTS.md` files, CI jobs, test commands, package checks, and release protections remain in force.
- This specification and its accompanying plan and tasks are proposals until human approval; the approval gate precedes remaining adoption implementation.
- Clarification outcome (2026-11-30): feature branches start at `origin/dev` and target `dev`; work-in-progress intended for a later main release starts at `origin/nightly` and targets `nightly`, then follows `nightly` → `dev` → `release/*` → `main`. The issue identifies main-bound WIP and states why it is not ready for `dev` and its completion or promotion criteria.
