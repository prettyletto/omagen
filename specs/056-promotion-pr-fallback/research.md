# Research: Product Promotion Manual PR Handoff

## Evidence

- `docs/development/release-process.md` describes the product promotion workflow as opening a PR to `main` after it generates a branch.
- `.github/workflows/product-docs.yml` grants `pull-requests: write` and runs `gh pr create` after it has validated, committed, and pushed the promotion branch.
- The actual repository policy prevents Actions from creating PRs. PRs [#51](https://github.com/prettyletto/omagen/pull/51), [#36](https://github.com/prettyletto/omagen/pull/36), [#30](https://github.com/prettyletto/omagen/pull/30), and [#27](https://github.com/prettyletto/omagen/pull/27) record that branch generation succeeded and the operator opened the PR separately.
- Issue [#56](https://github.com/prettyletto/omagen/issues/56) records the user-visible defect and acceptance criteria.

## Current Workflow Boundary

The dispatch verifies that `dev` is still at the requested full SHA, checks the product source, creates a new `release/*` branch, materializes the root README and `.github/release-provenance.json`, runs projection and link checks, commits those generated files, then pushes the branch. The stable PR and merge are already required to preserve human review and verify exact provenance. The failure is the final PR-creation attempt, which occurs after all branch generation work has succeeded.

## Design Decision

Use a manual handoff as the normal completion state. Remove the PR-write permission and the automatic `gh pr create` operation. After the successful push, write the exact branch, source SHA, `main` target, comparison link, suggested title, and existing PR body to the workflow summary. Keep the existing source guard, branch validation, generation checks, commit, push, concurrency group, and stable CI unchanged.

## Alternatives Considered

- **Enable the repository setting for Actions PR creation**: rejected by the user constraint; it would grant broader automation authority than needed.
- **Add a personal access token or app credential**: rejected for the same reason and because the operator can open the already-generated branch as a PR.
- **Attempt `gh pr create` and catch its failure**: rejected because every run would still exercise a blocked operation and emit a failure-looking error after successful publication. The manual PR path is the expected policy, so the workflow should finish directly with that instruction.
- **Print only the branch name**: rejected because it leaves the operator to reconstruct the source SHA, compare target, title, and review text from earlier logs.

## Validation Design

Add a regression check in the existing documentation quality job. It should confirm the workflow retains the exact-source generation/push path, lacks PR creation permission and commands, and writes all required handoff data to `GITHUB_STEP_SUMMARY` after the push step. Keep the test dependency-free with Python's standard library. Run the existing documentation checks and full package gate; the hosted manual dispatch itself is not run from this local checkout.
