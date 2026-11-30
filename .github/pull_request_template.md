## Summary

<!-- What changed and why? -->

## Issue and specification

- Issue: Closes #
- Approved specification: `specs/NNN-short-name/spec.md` or URL
- Branch route: feature from `origin/dev` to `dev` / main-bound work-in-progress from `origin/nightly` to `nightly`

## Delivered scope and tasks

<!-- Summarize the approved scope delivered and list completed task IDs. -->

## Approved specification changes

<!-- Link any updated and reapproved requirements, or write "None". Do not leave unapproved deviations here. -->

## Bounded context

- [ ] Palette/generation
- [ ] Lifecycle/recovery
- [ ] Demo
- [ ] QML/UI
- [ ] Runtime
- [ ] Bar
- [ ] Packaging/release
- [ ] Documentation/governance

## Safety and compatibility

- [ ] Backend session authority and ownership boundaries are preserved.
- [ ] Existing QML↔Go command names, fields, and exit behavior are preserved.
- [ ] User-owned themes, shell configuration, backgrounds, and hooks are protected.
- [ ] Both plugin manifests remain separate and valid.
- [ ] No secrets or private user data are included.

## Validation

- [ ] Focused tests passed.
- [ ] `GOCACHE=/tmp/omagen-gocache ./scripts/v1-check.sh` passed.
- [ ] `python3 scripts/marketplace-preflight.py` passed or review-required capabilities are documented.
- [ ] QML behavior tests were run, or the environment limitation is recorded.
- [ ] Real Omarchy/Hyprland validation was run, or the limitation is recorded.
- [ ] Documentation was updated.

### Validation evidence

<!-- Map acceptance criteria to tests/checks and record results or unavailable live checks. -->

## Definition of Done

- [ ] Implementation satisfies the approved specification and all tasks are complete.
- [ ] Bug fixes include regression tests; new or changed behavior includes behavioral tests, or the approved plan documents why automation is infeasible and names an alternative check.
- [ ] Applicable repository gates pass, or unavailable live checks are recorded with the limitation.
- [ ] Documentation and package artifacts are current.
- [ ] Issue, specification, branch, completed tasks, and pull request are traceable.
- [ ] Required reviews and checks for the target branch pass.
