# Quickstart: Omagen Issue-Driven SDD

This guide describes the approved future workflow. Issue #45 is still awaiting
human approval; do not use its implementation steps until that approval is
recorded.

## Prerequisites

- Codex CLI with the repository's `.agents/skills/speckit-*` skills available.
- `specify` CLI pinned to the release recorded in `.specify/init-options.json`.
- GitHub access to `prettyletto/omagen` Issues and pull requests.
- A selected issue with scope, evidence, testable acceptance criteria, a
  verification approach, feature or main-bound WIP type, priority, dependencies,
  suggested labels, and milestone. Main-bound WIP issues also state why they are
  not ready for `dev` and their completion or promotion criteria.

## Prepare a new issue

1. Create or triage the GitHub issue before creating a development branch.
2. When the issue enters implementation, create a dedicated branch. Feature
   work uses `origin/dev` and targets `dev`:

   ```sh
   git fetch origin dev
   git switch -c codex/issue-<number>-<short-slug> origin/dev
   ```

   Work-in-progress intended for a later main release uses `origin/nightly` and
   targets `nightly`. The issue records why it is not ready for `dev` and its
   completion or promotion criteria:

   ```sh
   git fetch origin nightly
   git switch -c codex/issue-<number>-<short-slug> origin/nightly
   ```

   Do not create a branch for review-only backlog work. Main-bound WIP joins the
   promotion lifecycle through `dev` and generated `release/*`; it is not
   promoted directly from `nightly` to `main`.

3. In the Codex session for the repository, prepare a unique feature directory
   such as `specs/123-fix-preview-cleanup/` by setting Spec Kit's native
   `SPECIFY_FEATURE_DIRECTORY` override. Use the zero-padded GitHub issue
   number so concurrent branches do not choose the same sequential number.
4. Invoke `$speckit-specify` with the issue requirements. Ensure `spec.md`
   contains the GitHub issue URL and defines scope, exclusions, user scenarios,
   testable requirements, acceptance criteria, a verification approach, and
   success criteria.
5. Invoke `$speckit-clarify` before planning. Answer material questions in the
   session so they are added to the spec. If no material ambiguity exists,
   record that result.
6. Invoke `$speckit-plan`, then `$speckit-tasks`, and then the read-only
   `$speckit-analyze`. Review each generated artifact against the repository's
   `AGENTS.md`, domain recipe, architecture contract, and constitution.
7. Stop for explicit human approval after analysis. Record the approval and
   approved spec revision in the issue or PR before implementation.
8. Only after approval, invoke `$speckit-implement`. If implementation requires
   a scope or behavior change, update the spec and repeat review before
   continuing.

## Validate and open a pull request

- For Go changes, run from `backend/`:

  ```sh
  GOCACHE=/tmp/omagen-gocache go test ./...
  GOCACHE=/tmp/omagen-gocache go test -race ./...
  GOCACHE=/tmp/omagen-gocache go vet ./...
  ```

- For packaging or QML changes, run `GOCACHE=/tmp/omagen-gocache
  ./scripts/v1-check.sh` and `qmllint` when available.
- Preserve the bundled backend provenance check when Go sources change. Record
  unavailable live Omarchy/Hyprland checks in the handoff.
- Bug fixes include regression tests; new or changed behavior includes
  behavioral tests tied to acceptance criteria. If automated verification is
  not feasible, the approved plan records why and defines an alternative check.
- Use the pull request template to link the issue and approved spec, summarize
  completed tasks, and record test and CI evidence.
- Follow the existing branch and release process; a feature workflow does not
  authorize merges, branch deletion, or history rewriting.

## Adoption bootstrap checks

The current adoption work uses branch
`codex/issue-45-spec-kit-adoption` from `origin/dev` at
`375313c268b875301f6708453eb1e5715d0c6e4b`. The prepared feature directory is
`specs/045-spec-kit-adoption/`. `specify check` passed in this environment; the
final human review and repository quality gate remain before implementation
completion.
