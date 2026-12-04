# Omagen agent guide

Omagen is an Omarchy Quattro plugin. QML presents the overlay and bar widget;
the bundled Go backend owns theme generation, durable sessions, filesystem
mutation, Demo, Apply, and recovery.

## Start here

Read `docs/development.md`, classify the task with
`scripts/agent-context <domain>`, then read one recipe under
`docs/agents/recipes/` and the architecture contract it names. Inspect the
target and direct callers before expanding context. Run focused checks first,
then the repository gate, and record unavailable live checks in the handoff.
The branch lifecycle is `nightly` → `dev` → generated `release/*` → `main`;
see `docs/development/release-process.md` for the exact promotion and
provenance rules. Feature branches start from `origin/dev` and open pull
requests to `dev`. Work-in-progress intended for a later main release starts
from `origin/nightly` and opens a pull request to `nightly`; its issue records
that it is main-bound WIP, why it is not ready for `dev`, and its completion or
promotion criteria. It proceeds through the documented `nightly` → `dev` →
generated `release/*` → `main` lifecycle; it MUST NOT bypass `dev` or the
release process. Do not introduce historical branch, old-preview, or
deleted-path assumptions into new docs or code.

## Issue and specification workflow

Every planned engineering change MUST have a GitHub issue before work begins.
Acceptance criteria MUST be testable, and the issue or specification MUST state
how they will be verified. When implementation starts, create one dedicated
issue branch from the applicable baseline above and open its pull request
against the paired target. Use `codex/issue-<number>-<short-slug>` unless the
issue specifies another convention. Do not create inactive branches for
backlog items.

Follow this sequence: issue → branch → specification → clarification →
technical plan → tasks → consistency analysis → explicit human approval →
implementation → validation → pull request. Use the native Spec Kit Codex
skills individually and keep artifacts under
`specs/<three-digit-issue>-<short-name>/`. Run `$speckit-implement` only after
explicit human approval of the completed specification package. If no material
clarification is needed, record that outcome before planning. Scale the detail
to the change's complexity and risk.

The approved specification is the source of requirements. If implementation
shows that a requirement must change, stop, update the specification, repeat
the consistency review, and obtain human approval before continuing. Do not
silently reinterpret or broaden approved scope. The constitution in
`.specify/memory/constitution.md` defines non-negotiable principles; this file
defines process and repository safety rules; `docs/architecture/` describes
current technical contracts. Existing code is evidence of current behavior,
not authorization to override an approved requirement. Surface conflicts
between these sources in the specification and resolve them before
implementation.

**Definition of Ready**: the issue has problem evidence, scope, and acceptance
criteria; the linked specification is testable; material clarifications are
resolved; the plan and tasks include dependencies, a test design mapped to
acceptance criteria, and relevant quality gates; any main-bound WIP route has
its purpose and completion or promotion criteria recorded; consistency
analysis has no unresolved critical finding; and a human has explicitly
approved implementation.

**Definition of Done**: implementation satisfies the approved specification;
tasks are complete; bug fixes have regression tests and new or changed behavior
has behavioral tests, unless the approved plan documents why automation is not
feasible and specifies an alternative check; relevant repository gates pass
(or unavailable live checks are recorded); documentation and package
artifacts are current; issue, specification, branch, and PR are traceable; and
required PR reviews and checks pass for the target branch.

## Global invariants

- The backend session record is the authority for baseline, rollback, and
  interrupted Apply state. QML state is a view and request coordinator.
- Apply, Cancel, Quit, recovery, preview cleanup, and Demo cleanup must remain
  ownership-aware and must not remove unrelated user resources.
- Palette, colorspace, contrast, and six-variant generation semantics are
  protected contracts. Structural work must not rewrite their algorithms.
- QML must use the existing Go JSON wire contract; do not casually rename
  commands, fields, stdout/stderr messages, or exit codes.
- Omarchy/Quattro owns native shell and widget layout. Omagen's bar, runtime
  bridge, and shell effects are additive or explicitly opted into.
- `pretty.omagen` is the overlay/bar-widget plugin; `pretty.omagen.bar` is the
  full bar plugin. Do not merge their manifests or ownership.
- User theme files, native `shell.json`, Hyprland state, and backgrounds are
  not Omagen-owned unless a session transaction recorded exact ownership.

## Bounded contexts

| Context | Start here | Main source |
| --- | --- | --- |
| Palette | `docs/agents/recipes/palette-engine-change.md` | `backend/internal/imageanalysis`, `palette`, `colorspace`, `contrast` |
| Generation | `docs/architecture/backend.md` | `backend/internal/generation`, `theme` |
| Lifecycle/recovery | `docs/agents/recipes/lifecycle-change.md` | `backend/internal/session`, `apply`, `preview`, `cleanup`, `qml/controllers` |
| QML UI | `docs/agents/recipes/qml-ui-change.md` | `qml/views`, `qml/components`, `qml/app`, `qml/controllers`, `Omagen.qml` |
| Live Canvas/Studio | `docs/agents/recipes/live-canvas-change.md` | `qml/views/LiveCanvasPanel.qml`, `qml/components/AdvancedStyleEditor.qml`, `qml/controllers`, `backend/internal/studio` |
| Style editor | `docs/agents/recipes/style-editor-change.md` | `qml/components/AdvancedStyleEditor.qml`, `qml/features/style-editor`, focused style controls |
| Bar | `docs/agents/recipes/bar-change.md` | `bar`, `OmagenBar.qml`, `NativeBarClone.qml`, `backend/internal/bar`, `barprofile` |
| Look & Feel | `docs/agents/recipes/look-feel-change.md` | `backend/internal/lookfeel`, `qml/views/live-canvas/LookFeelStep.qml` |
| Theme editing | `docs/agents/recipes/theme-edit-change.md` | `backend/internal/themeedit`, `qml/gateways/ThemeGateway.qml`, `qml/controllers/ThemeEditController.qml` |
| Runtime | `docs/agents/recipes/runtime-adapter-change.md` | `backend/internal/runtime`, `bin/studio-theme-set` |
| Packaging | `docs/agents/recipes/packaging-release.md` | `manifest.json`, `bar-manifest.json`, `install.sh`, `scripts`, `.github` |

Use `scripts/agent-context <domain>` to print the compact route for a task.
Read callers and callees only when the change crosses a documented seam.

## Documentation routing

- Current architecture lives under `docs/architecture/`.
- Operational recipes and context routing live under `docs/agents/`.
- User and contributor guides remain under `docs/` and are indexed by
  `docs/README.md`.
- Architectural decisions live under `docs/adr/`.
- Optional roadmaps and implementation plans live under `docs/plans/`; they
  are never a substitute for current source or architecture contracts.
- Do not read `docs/plans/**` unless the task is specifically about planning,
  roadmap work, or historical implementation context.
- Do not automatically read every Markdown file, the whole QML tree, or all
  backend packages. Start with one recipe and expand from dependency evidence.

## Source routing

- Backend commands are adapters over domain packages; command parsing belongs
  under `backend/internal/cli`, while transaction behavior belongs in its
  domain package.
- `qml/gateways` owns bounded backend command seams and `qml/services` owns the
  compatibility façade plus settings/image helpers; views should not spawn the
  backend directly.
- `qml/controllers` owns feature busy/pending state and asynchronous
  Preview/Demo/Apply sequencing; `Omagen.qml` remains the composition root.
- `qml/features/style-editor` owns pure staged-document transformations; it
  must not write files, start backend operations, or own session state.
- `Omagen.qml` is the application composition root. Keep domain state and
  rendering in the nearest bounded QML file when extracting code.
- `OmagenBarWidget.qml` is launcher/status integration. Full bar composition
  belongs under `bar/` and the `pretty.omagen.bar` entry point.

## Testing expectations

Interactive Omagen testing MUST use a private desktop session with its own
compositor, HOME, XDG directories, and process group. Do not target the user’s
live desktop, shell, or installed plugins. Follow `skills/testing-omagen/SKILL.md`
and `docs/development/ui-testing.md`; if private input or portal access is
unavailable, report the incomplete check instead of falling back to the host.

When an Omagen change affects a tested flow, UI, command, wire contract,
package, release process, or testing dependency, update the affected tests,
fixtures, automation, and testing guidance in the same change. If an update or
check cannot be completed, record the exact gap and follow-up in the handoff.

For Go changes, run from `backend/`:

```sh
GOCACHE=/tmp/omagen-gocache go test ./...
GOCACHE=/tmp/omagen-gocache go test -race ./...
GOCACHE=/tmp/omagen-gocache go vet ./...
```

For packaging or QML changes, run `GOCACHE=/tmp/omagen-gocache
./scripts/v1-check.sh`; run `qmllint` when available. For lifecycle, Demo,
runtime, or bar changes, state any live Omarchy/Hyprland checks that were not
possible in the current environment. Preserve the bundled backend binary
provenance check when backend sources change.

## Agent skills

### Issue tracker

This repository tracks work in GitHub Issues for `prettyletto/omagen`. See
`docs/agents/issue-tracker.md`.

### Triage labels

Use the repository's default five-role triage vocabulary. See
`docs/agents/triage-labels.md`.

### Domain docs

This repository uses domain-routed architecture documents rather than one
global context file. See `docs/agents/domain.md` and `context-map.yaml`.

### Repo-local live UI skill

For interactive Omagen testing, read `skills/testing-omagen/SKILL.md` and use
a private desktop session as described there. This skill does not replace the
normal Go, QML, or packaging tests.

## Handoff

Use `docs/agents/handoff-template.md` for a focused handoff. Include the
bounded context, files changed, contracts preserved, tests run, and manual
validation still required.
