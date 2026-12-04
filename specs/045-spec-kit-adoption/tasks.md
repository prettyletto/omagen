---

description: "Remaining adoption tasks after human approval of this package"
---

# Tasks: GitHub Spec Kit Adoption and Issue Traceability

**Input**: Design documents from `specs/045-spec-kit-adoption/`

**Prerequisites**: `spec.md`, `plan.md`, and `research.md` (complete); human approval was recorded on 2026-11-30 through the user's `$speckit-implement` invocation.

**Tests**: No new software tests are required for the documentation and GitHub form changes. Review the forms for testable acceptance criteria and verification approach, run the existing repository validation gate, and inspect the rendered forms.

**Organization**: Tasks are grouped by the user stories in `spec.md`.

## Phase 1: Setup (Shared Infrastructure)

The pinned Spec Kit CLI, native Codex integration, shared `.specify/` scaffolding, and feature artifacts are prepared on the adoption branch. No additional project setup or CI infrastructure is planned.

## Phase 2: Foundational (Blocking Prerequisites)

There are no remaining runtime or test infrastructure prerequisites. The responsible engineer approved this specification package on 2026-11-30; implementation is in progress.

## Phase 3: User Story 1 - Start Engineering Work from a Tracked Issue (Priority: P1) 🎯 MVP

**Goal**: Ensure every planned change starts from an issue that records enough information to create an issue-linked specification and implementation branch.

**Independent Test**: Review a feature and a main-bound WIP issue and confirm each has testable acceptance criteria, verification approach, and the correct branch source and pull request target. Confirm the WIP issue states why it is not ready for `dev` and its completion or promotion criteria.

### Implementation for User Story 1

- [x] T001 [US1] Add the engineering issue form with problem, evidence, bounded scope, testable acceptance criteria, verification approach, feature or main-bound WIP type, priority, dependencies, suggested labels, milestone, a post-creation specification path/URL field, and the Definition of Ready checklist in `.github/ISSUE_TEMPLATE/engineering.yml`. Main-bound WIP submissions must state why they are not ready for `dev` and their completion or promotion criteria (FR-001, FR-010, FR-012, FR-017, SC-007, SC-008).
- [x] T002 [US1] Finalize issue-to-specification traceability and the workflow in `AGENTS.md`: feature branches start at `origin/dev` and target `dev`; main-bound WIP branches start at `origin/nightly` and target `nightly`, then follow `nightly` → `dev` → `release/*` → `main`; the issue states why the WIP is not ready for `dev` and its completion or promotion criteria. Retain issue-number branch/spec naming, approval sequence, testable criteria, test design, and Definitions of Ready/Done (FR-002 through FR-009, FR-017, SC-008).

**Checkpoint**: Contributors can record a planned change and identify its branch and specification path without reserving an inactive branch.

---

## Phase 4: User Story 2 - Prepare and Approve the Change Before Coding (Priority: P1)

**Goal**: Keep approved requirements, current architecture contracts, and human approval authority clear before implementation.

**Independent Test**: Review the constitution, `AGENTS.md`, and architecture index together; verify that intended requirements remain specification-authoritative, safety and current contracts remain explicit, and acceptance criteria and verification tests are required before approval.

### Implementation for User Story 2

- [x] T003 [US2] After human approval, set the ratification date and remove the temporary Sync Impact Report from `.specify/memory/constitution.md`, retaining the approved testability, regression-test, behavioral-test, human-accountability, and simplicity principles (FR-008, FR-017).
- [x] T004 [US2] Reconcile the stale document-authority statement with the approved specification, constitution, `AGENTS.md`, architecture, and source roles in `docs/architecture/README.md` (FR-003, FR-004, FR-009).

**Checkpoint**: Contributors can resolve requirements and architecture conflicts without silently overriding the approved specification or Omagen safety rules.

---

## Phase 5: User Story 3 - Implement and Review Without Losing Existing Contracts (Priority: P2)

**Goal**: Make pull request traceability and the existing release lifecycle visible while retaining current validation and release protections.

**Independent Test**: Inspect a sample pull request using the new template and the release process summary; confirm issue/spec links, validation evidence, and the generated `release/*` promotion path are visible.

### Implementation for User Story 3

- [x] T005 [P] [US3] Add pull request fields for issue/spec links, delivered scope, completed tasks, validation evidence, approved deviations, review readiness, and the Definition of Done checklist in `.github/pull_request_template.md` (FR-011, FR-012, FR-017).
- [x] T006 [P] [US3] Update the release path summary to include the generated `release/*` branch in `docs/development/README.md` (FR-013).
- [x] T011 [US3] Correct `docs/development.md` to describe `nightly` → `dev` → generated `release/*` → `main`, including creation from the validated `dev` head and a reviewed pull request to `main`; verify against the release process and existing documentation checks (FR-018; amendment approved 2026-11-30; relative Markdown links and `git diff --check` passed).

**Checkpoint**: Pull requests expose traceability and validation evidence, and the contributor index accurately describes the existing promotion flow.

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Verify the prepared governance changes fit existing quality and release controls.

- [x] T007 Review the rendered issue and pull request forms at `.github/ISSUE_TEMPLATE/engineering.yml` and `.github/pull_request_template.md` against testable acceptance criteria, verification approach, validation evidence, main-bound WIP routing criteria, and FR-001/FR-010 through FR-013/FR-017/SC-007/SC-008 in `specs/045-spec-kit-adoption/spec.md`. GitHub rendered the engineering issue form on main; GitHub Markdown rendering of the PR template showed its headings and checkboxes. Local source review and YAML parsing also passed.
- [x] T008 Confirm Codex can discover and invoke the generated skills in `.agents/skills/speckit-*` and verify the recorded version and integration in `.specify/init-options.json` (FR-015, FR-016, SC-006).
- [x] T009 Run `specify check` and `GOCACHE=/tmp/omagen-gocache ./scripts/v1-check.sh`; review target-branch CI and bundled-backend provenance results without changing their workflows (FR-013, FR-016, SC-004). `specify check` and the full local gate passed with Qt 6 `qmllint` first in the command `PATH`; the default `/usr/bin/qmllint` is Qt 5. The latest `origin/dev` quality and bundled-backend runs both passed for SHA `375313c268b875301f6708453eb1e5715d0c6e4b` on 2026-10-28.
- [x] T010 Confirm the final change set contains no application behavior, release workflow, branch-protection, CI, or history changes outside the approved scope in `specs/045-spec-kit-adoption/spec.md` (FR-013, FR-014, SC-005).

---

## Dependencies & Execution Order

### Phase Dependencies

- **Phase 1 Setup**: Complete in the adoption preparation branch.
- **Phase 2 Foundational**: No remaining infrastructure prerequisite; human approval blocks implementation.
- **User Stories**: Begin only after approval. User Stories 1 and 2 establish the core workflow and may proceed in parallel by file; User Story 3 may proceed in parallel on separate files.
- **Polish**: Depends on the issue form, policy documents, and PR template being complete.

### User Story Dependencies

- **User Story 1 (P1)**: Can be implemented independently; creates the issue intake and issue-to-branch/spec guidance.
- **User Story 2 (P1)**: Can be implemented independently; finalizes governance authority and resolves architecture documentation conflicts.
- **User Story 3 (P2)**: Can be implemented independently; it uses the agreed issue/spec link convention and preserves the documented release process.

### Within Each User Story

- Update the approved requirement or its documentation before widening implementation scope.
- Keep issue form, pull request form, and documentation changes aligned with the IDs in `spec.md`.
- Run the final validation only after all story changes are integrated.

### Parallel Opportunities

- T001 and T005 modify different GitHub form files and can proceed in parallel after approval.
- T003 and T004 modify different governance documents and can proceed in parallel after approval.
- T006 can proceed in parallel with the form and constitution changes.
- T007 through T010 depend on the relevant implementation tasks being complete.

---

## Parallel Example: User Stories 1 and 3

After human approval, different contributors may work on the intake form and PR/release guidance in parallel:

```text
Task: T001 .github/ISSUE_TEMPLATE/engineering.yml
Task: T005 .github/pull_request_template.md
Task: T006 docs/development/README.md
```

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Wait for explicit human approval of the complete specification package.
2. Complete User Story 1 so a new issue captures required intake fields and identifies its issue-specific branch/spec path.
3. Review that workflow against the approved issue before continuing.

### Incremental Delivery

1. Complete User Stories 1 and 2 to establish issue traceability and the approved requirements authority.
2. Complete User Story 3 for PR traceability and the release-path documentation correction.
3. Complete Phase 6 validation and prepare a pull request linked to issue #45 and this specification.

## Notes

- `[P]` marks tasks that edit different files and do not depend on each other.
- `[US1]`, `[US2]`, and `[US3]` map to the user stories in `spec.md`.
- The approval gate is external to task completion: no task may begin before explicit human approval.
- No test files, application sources, CI workflows, or release automation are in scope.
