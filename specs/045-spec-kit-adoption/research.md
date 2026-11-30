# Research: GitHub Spec Kit Adoption and Issue Traceability

**Date**: 2026-11-30
**Feature**: [spec.md](spec.md)

## Decisions

### Pin the official Spec Kit release tag

**Decision**: Use Spec Kit `v1.4.5`, installed with:

```sh
uv tool install specify-cli --from git+https://github.com/github/spec-kit.git@v1.4.5
```

**Rationale**: The official release page identifies `v1.4.5` as latest and
publishes that exact source-install command. The official installation guide
recommends a pinned GitHub release tag. Pinning makes the CLI and generated
scaffold reproducible; it is clearer than following an unpinned package or
development branch.

**Alternatives considered**: The official PyPI route (`specify-cli==1.4.5`) is
supported, but does not match the installation guide's recommended source-tag
route. An unpinned `uv tool install specify-cli` would float to a new version.

### Initialize in place with Codex skills

**Decision**: Use `specify init --here --force --non-interactive
--integration codex --script sh --integration-options='--events false'` from the
adoption branch.

**Rationale**: Omagen is an existing non-empty repository; the official
brownfield guidance documents in-place initialization with `--here --force`
and advises reviewing the generated diff. The `codex` integration installs
skills under `.agents/skills/speckit-*/SKILL.md`, which Codex invokes with
`$speckit-*` names. The repository had no `.specify/` project before this
initialization, so the generated paths were new. Events were disabled to keep
the human-controlled sequence explicit.

**Alternatives considered**: A new project directory does not fit the current
repository. Installing the optional Git extension is unnecessary because
Omagen already has an issue-linked branch policy and the user requires
branches to be created only when work begins.

### Use native commands separately and preserve the final human gate

**Decision**: Invoke `$speckit-constitution`, `$speckit-specify`,
`$speckit-clarify`, `$speckit-plan`, `$speckit-tasks`, and `$speckit-analyze`
individually. Invoke `$speckit-implement` only after explicit approval of the
completed package.

**Rationale**: Official existing-project guidance recommends invoking each
skill separately and reviewing each result. The generated `speckit` aggregate
workflow omits clarification and analysis and moves from tasks to
implementation. Individual native commands retain the toolkit conventions
while honoring Omagen's required post-analysis human approval gate.

**Alternatives considered**: Running the generated aggregate workflow would
not enforce Omagen's full sequence. Adding a custom workflow engine or event
hook would duplicate native commands and introduce unnecessary infrastructure.

### Use issue-number feature folder names with native Spec Kit support

**Decision**: Name the feature folder `specs/<three-digit-issue>-<slug>/`,
using Spec Kit's `SPECIFY_FEATURE_DIRECTORY` override. For issue #45, use
`specs/045-spec-kit-adoption/`.

**Rationale**: The initialized default is sequential numbering. Independent
feature branches from the same `dev` baseline could each select the same next
number. The issue number provides a stable unique identity and keeps issue to
spec links obvious while remaining within Spec Kit's conventional
`NNN-short-name` directory pattern.

**Alternatives considered**: Keep sequential numbering and resolve collisions
at merge time; that adds avoidable merge conflicts. Derive the folder only from
the branch name; the Spec Kit docs make feature directory and Git branch
independent.

### Preserve the existing release and quality controls

**Decision**: Keep `nightly → dev → release/* → main`, existing CI and package
validation, and the bundled-backend provenance workflow. Add no CI, PR
automation, branch-protection settings, or merge automation.

**Rationale**: `docs/development/release-process.md` specifies a generated
`release/*` branch from the exact validated `dev` head. `.github/workflows/
product-docs.yml` creates that branch, while
`.github/workflows/verify-bundled-backend.yml` protects stable promotions. The
top-level `docs/development/README.md` summary omits the generated branch and
the architecture index has a stale documentation-authority rule; both can be
reconciled with text edits without changing workflows.

**Alternatives considered**: Changing the release branch lifecycle or adding a
new check would not meet the approved requirement and has no demonstrated
technical need.

### Route features and main-bound work in progress

**Decision (human clarification, 2026-11-30)**: Feature branches start from
`origin/dev` and target `dev`. Work-in-progress intended for a later main
release starts from `origin/nightly` and targets `nightly`; its issue records
why it is not ready for `dev` and its completion or promotion criteria. It
then follows `nightly` → `dev` → `release/*` → `main`.

**Rationale**: This preserves `dev` as the feature integration target and uses
`nightly` for issue-tracked work that is not yet ready for `dev` but is intended
to progress toward a main release. The issue makes the reason and promotion
conditions reviewable. The established `dev` and generated release stages
remain required before `main`.

**Alternatives considered**: Routing all issue work through `nightly` would
weaken `dev` as the normal feature integration target; routing unfinished work
directly to `main` would bypass the existing promotion and release process.

## Verified Environment

- Spec Kit CLI: `1.4.5`; resolved source commit: `6ba8beefff8d6408cadd62038e92d459093e33a8`. The official release page still marks `v1.4.5` as latest on 2026-11-30.
- `specify check`: passed; Codex CLI was detected.
- `specify integration list`: Codex is installed and is the default integration.
- Existing repository baseline: `origin/dev` at
  `375313c268b875301f6708453eb1e5715d0c6e4b`.
- GitHub issue: [#45 — Adopt GitHub Spec Kit for Codex and issue traceability](https://github.com/prettyletto/omagen/issues/45).
- Current issue review labels and milestones are tracked in GitHub; the feature
  does not add a separate tracker or automation service.

## Official Sources

- [Spec Kit releases](https://github.com/github/spec-kit/releases/tag/v1.4.5)
- [Spec Kit installation guide](https://github.com/github/spec-kit/blob/main/docs/installation.md)
- [Adopting Spec Kit in an existing project](https://github.github.com/spec-kit/how-to/existing-projects.html)
- [Codex CLI integration](https://github.github.com/spec-kit/integrations/codex.html)
- [Core commands and project initialization](https://github.github.com/spec-kit/overview/core.html)
