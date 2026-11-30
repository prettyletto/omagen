# Implementation Plan: GitHub Spec Kit Adoption and Issue Traceability

**Branch**: `codex/issue-45-spec-kit-adoption` | **Date**: 2026-11-30 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/045-spec-kit-adoption/spec.md`

## Summary

Adopt GitHub Spec Kit's native Codex integration for Omagen's issue-driven SDD
workflow. The preparation branch is based on the approved `origin/dev` SHA. It
contains the pinned Spec Kit scaffold, proposed Omagen constitution, reconciled
root `AGENTS.md`, and the issue-linked feature artifacts. After approval, the
remaining work is to make the GitHub issue and pull request templates enforce
traceability, reconcile two conflicting documentation statements, and verify
the existing repository gates. No application code or release workflow is
changed.

The proposed operating sequence is issue → branch when work begins →
specification → clarification → plan → tasks → consistency analysis → human
approval → implementation → existing validation → pull request. Feature work
starts from `origin/dev` and targets `dev`. Work-in-progress intended for a
later main release starts from `origin/nightly` and targets `nightly`; its issue
records why it is not ready for `dev` and its completion or promotion criteria.
It then follows `nightly` → `dev` → `release/*` → `main`. Invoke the
native Codex skills individually. The generated aggregate `speckit` workflow
omits clarification and consistency analysis and proceeds from tasks to
implementation, so it MUST NOT be used as the Omagen default.

## Technical Context

**Language/Version**: N/A for the adoption change; Omagen remains a Go and QML plugin.

**Primary Dependencies**: GitHub Spec Kit CLI `1.4.5`, installed from the official
`v1.4.5` release tag; Codex CLI integration; `uv` for the pinned tool install;
GitHub Issues and pull requests.

**Storage**: Markdown and YAML files in Git; issue state and approval evidence in
GitHub. No application data or schema changes.

**Testing**: `specify check`; review the rendered issue form and pull request
template; run `GOCACHE=/tmp/omagen-gocache ./scripts/v1-check.sh`; rely on the
existing required CI and backend provenance workflows. No new software tests
are required for this documentation-only change. The issue form must request a
verification approach; future behavior changes must have behavioral tests tied
to acceptance criteria, and bug fixes must have regression tests. An approved
plan must state a reason and an alternative check when automation is infeasible.

**Target Platform**: Omagen repository contributors using Codex on Linux/macOS
or other platforms supported by Spec Kit; GitHub-hosted repository workflows.

**Project Type**: Omarchy Quattro plugin repository plus engineering governance
and contributor workflow.

**Performance Goals**: Not applicable. The change adds no runtime behavior.

**Constraints**: No application behavior changes; no release workflow, branch
protection, required check, or history changes; no automatic implementation,
commit, merge, or branch deletion; preserve existing quality gates; avoid new
CI or other infrastructure without demonstrated necessity.

**Scale/Scope**: One repository, one initial governance issue, concurrent issue
branches, and the existing `nightly → dev → release/* → main` release path.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Assessment | Evidence / constraint |
| --- | --- | --- |
| Issue-linked, specification-first delivery | Pass | Issue #45 and this linked specification package exist. Feature work targets `dev`; main-bound WIP targets `nightly` before promotion. The responsible engineer approved implementation by invoking `$speckit-implement` on 2026-11-30. |
| Ownership-aware safety and recovery | Pass | No runtime source or ownership behavior changes are planned. |
| Bounded architecture and compatibility | Pass | The plan is limited to governance documents, native Spec Kit scaffolding, and GitHub templates. Existing domain guidance remains in force. |
| Testable requirements and verification | Pass | Acceptance criteria are testable; future behavior changes require mapped tests or a documented alternative when automation is infeasible. Existing gates remain unchanged. |
| Controlled release and human accountability | Pass | Preserve `nightly → dev → release/* → main`; do not modify protected branches, release automation, or history. |
| Simplicity and justified complexity | Pass | Use native Spec Kit artifacts and existing quality gates; add no new CI or workflow service. |

The constitution was approved and ratified on 2026-11-30. The generated
implementation workflow is not used because it does not enforce Omagen's
complete approval sequence.

## Phase 0: Research Summary

See [research.md](research.md). Official documentation confirms the pinned
installation, existing-project initialization, Codex skill location, and native
commands/artifacts. The current stable release is `v1.4.5` as of 2026-11-30.

## Phase 1: Design and Contracts

### Data Model

See [data-model.md](data-model.md). The workflow uses logical GitHub and
specification records only; no application data model or database is added.

### Contracts

No external API, Go/QML wire protocol, or package manifest changes are proposed.
The contributor-facing contract is captured by the issue and pull request
templates plus the definitions of ready and done in the repository guidance.

### Quickstart

See [quickstart.md](quickstart.md) for the contributor sequence, native Codex
skills, approval gate, and existing validation commands.

## Project Structure

### Documentation (this feature)

```text
specs/045-spec-kit-adoption/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── tasks.md
└── checklists/
    └── requirements.md
```

The consistency analysis is read-only and is presented with this handoff; it is
not written as a new repository file by the native `$speckit-analyze` skill.

### Source Code (repository root)

```text
.agents/skills/speckit-*/SKILL.md          # native Codex command skills
.specify/                                  # native shared Spec Kit scaffolding
.specify/memory/constitution.md            # proposed Omagen principles
AGENTS.md                                  # SDD workflow and authority model
.github/ISSUE_TEMPLATE/engineering.yml     # planned issue intake form
.github/pull_request_template.md           # planned traceability and review form
docs/architecture/README.md                # planned authority statement reconciliation
docs/development/README.md                  # planned release-path summary correction
```

**Structure Decision**: Use the native `.specify/` and `.agents/skills/`
scaffolding and the default `specs/` tree. Name feature folders with a
zero-padded issue number and short slug, such as `specs/045-spec-kit-adoption/`.
This uses Spec Kit's native `SPECIFY_FEATURE_DIRECTORY` override and avoids
collisions when concurrent feature branches start from the same `dev` baseline.
Work-in-progress intended for a later main release starts from `nightly` when
its issue records why it is not ready for `dev` and its completion or promotion
criteria. Do not install the optional Git extension; GitHub issue and branch
behavior remains explicitly controlled by Omagen's instructions.

## Proposed Adoption Design

### Installation and initialization

- Pin the CLI to `v1.4.5` using the official `uv tool install specify-cli
  --from git+https://github.com/github/spec-kit.git@v1.4.5` route.
- Initialize the existing checkout with native Codex integration, shell
  scaffolding, and events disabled. The exact initialization and verified
  environment are recorded in [research.md](research.md).
- Commit the generated shared `.specify/` scaffolding and `.agents/skills/`
  files after review. Do not commit machine-local current-feature state.
- Keep Spec Kit release updates explicit: review the upstream release, update
  the recorded version, inspect generated diffs, and rerun the existing gate.

### Issue, branch, and specification traceability

- Every planned change begins with a GitHub issue. Assign a category label and
  milestone; use the existing five-role triage vocabulary where applicable.
- Create a branch only when an issue enters implementation, named
  `codex/issue-<number>-<slug>`. Feature work starts at `origin/dev` and targets
  `dev`; work-in-progress intended for a later main release starts at
  `origin/nightly` and targets `nightly`, then follows the existing promotion
  lifecycle. Its issue states why it is not ready for `dev` and its completion
  or promotion criteria.
- Use `specs/<zero-padded-issue>-<slug>/` for its native feature artifacts and
  include the canonical GitHub issue URL in `spec.md`.
- Link the specification from the issue. Keep the final PR linked to both the
  issue and the approved specification. Approval is recorded by a human in the
  issue or PR before the first implementation change.
- Use the existing milestones and labels already created for governance,
  lifecycle/recovery, and repository documentation/quality work.

### Repository authority and existing instruction compatibility

- The constitution defines non-negotiable engineering principles.
- Root and nested `AGENTS.md` files define workflow, safety, routing, and
  validation instructions.
- Approved specifications define intended requirements for their bounded
  change; `docs/architecture/` describes current architecture and contracts;
  source code is evidence of current behavior.
- Resolve the stale rule in `docs/architecture/README.md` that says source and
  `AGENTS.md` win whenever a document disagrees. Clarify that approved specs
  govern intended requirements, while AGENTS and architecture docs govern
  process/safety and current technical contracts. Do not weaken constitutional
  rules.
- Correct `docs/development/README.md`'s abbreviated release path to include
  generated `release/*` branches as documented in `release-process.md`.
- Approved amendment: correct the equivalent statement in `docs/development.md`
  to describe the generated release branch and reviewed pull request to `main`.
  Verify both summaries against `docs/development/release-process.md` and run
  the existing documentation checks. The responsible engineer approved the
  amendment on 2026-11-30.

### GitHub forms and definitions

- Add one engineering issue form with problem, evidence, bounded scope,
  testable acceptance criteria, verification approach, feature or main-bound
  WIP type, priority, dependencies, suggested labels, milestone, a
  spec path/link field that is filled after the spec is created, and the
  Definition of Ready checklist. Main-bound WIP also records why it is not
  ready for `dev` and its completion or promotion criteria.
- Add PR fields for issue and spec links, delivered scope, task completion,
  validation evidence, scope deviations, and review readiness.
- Include the Definition of Done checklist in the PR template.
- Keep Definition of Ready and Definition of Done close to the issue/PR
  workflow: the first requires testable requirements, a verification strategy,
  and artifact approval; the second requires conformance, complete tasks,
  required regression/behavior tests or an approved alternative, validation
  evidence, current docs/artifacts, traceability, and required PR checks/review.

### Testing and quality gates

- No new CI, testing framework, or workflow automation is needed.
- Validate Spec Kit environment with `specify check`; separately verify Codex
  can discover and invoke the generated skills in the desktop environment.
- Validate the new GitHub issue form and PR template by reviewing their
  rendered presentation and confirming every required field maps to an FR,
  including testable criteria, verification approach, and main-bound WIP
  routing criteria.
- Run `GOCACHE=/tmp/omagen-gocache ./scripts/v1-check.sh` and the target
  branch's required CI. Keep backend provenance validation unchanged. Since
  the planned changes do not touch Go or QML, do not run domain-specific Go
  suites unless the scope expands into those sources.
- Do not treat checklist completion or `$speckit-analyze` as human approval.
  Invoke `$speckit-implement` only after explicit approval.

## Complexity Tracking

No constitution violations or additional infrastructure are proposed. The
issue-number feature folder convention is a naming decision using Spec Kit's
existing override, not a new tool or service.
