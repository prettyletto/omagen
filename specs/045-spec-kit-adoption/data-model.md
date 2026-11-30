# Data Model: GitHub Spec Kit Adoption and Issue Traceability

This feature creates no application database or runtime data structures. The
following are workflow records used to make each change reviewable.

## Engineering Issue

- **Identity**: Unique GitHub issue number in `prettyletto/omagen`.
- **Required information**: Problem, evidence, scope, testable acceptance
  criteria, verification approach, feature or main-bound WIP type, priority,
  dependencies, suggested labels, milestone, specification link. Main-bound
  WIP issues also state why the work is not ready for `dev` and its completion
  or promotion criteria.
- **Relationships**: One planned change maps to one issue, feature specification
  package, implementation branch, and pull request.
- **Lifecycle**: Drafted → triaged → ready for specification → ready for human
  review → approved for implementation → in progress → pull request review →
  complete or closed.

## Feature Specification Package

- **Identity**: `specs/<three-digit-issue>-<short-name>/`.
- **Required artifacts**: `spec.md`, `plan.md`, `tasks.md`; `research.md`,
  `data-model.md`, `quickstart.md`, and checklists when relevant.
- **Requirement record**: Stable FR/SC identifiers, scope, exclusions, user
  scenarios, acceptance criteria, assumptions, and issue URL.
- **Relationships**: Belongs to one issue; is carried by that issue's branch;
  is linked from the pull request.
- **Lifecycle**: Draft → clarified → planned → tasked → analyzed → human
  approved → implemented and validated → retained with the issue and PR.
- **Clarification state**: Either accepted answers are recorded in the spec or
  the artifact records that no material question remains.

## Development Branch

- **Identity**: `codex/issue-<issue-number>-<short-slug>`.
- **Baseline and target**: Feature work starts from the exact fetched
  `origin/dev` head and targets `dev`. Work-in-progress intended for a later
  main release starts from the exact fetched `origin/nightly` head and targets
  `nightly`, then follows the existing promotion lifecycle through `dev` and
  generated release branches.
- **Creation rule**: Create only when the issue begins implementation; do not
  reserve branches for inactive backlog work.
- **Relationships**: One branch carries the corresponding spec package and
  opens a pull request linked to the same issue.
- **Lifecycle**: Created → implementation after approval → PR review → closed
  through normal repository policy.

## Human Approval Record

- **Identity**: A human-authored approval comment or review in the GitHub issue
  or pull request that identifies the specification revision being approved.
- **Required state**: Must occur after consistency analysis and before
  implementation begins.
- **Relationship**: Applies to one specification package revision. A material
  spec update invalidates approval for the changed requirements and requires
  renewed review.

## Pull Request

- **Identity**: GitHub pull request number and head SHA.
- **Required information**: Issue and spec links, delivered scope, completed
  tasks, test and CI evidence, deviations approved through the updated spec.
- **Relationships**: Links one implementation branch and issue; its final
  merged state remains controlled by repository protections and explicit human
  authorization.

## Constraints

- GitHub is the system of record for issue, approval, and PR lifecycle state.
- The tracked specification package is the durable requirements record; local
  Spec Kit feature selection state is machine-local and is not required for
  traceability.
- No generated record grants ownership of user theme files, shell state,
  backgrounds, or other runtime resources.
