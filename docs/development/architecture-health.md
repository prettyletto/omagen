# Repository health and architecture notes

This document preserves the behavior-preserving repository health audit
completed on 2026-08-31 and its evidence refresh from 2026-12-04. Current
snapshot statements below are limited to `origin/dev` commit
`6fba1a54d8cbec0b8cc1a1322ccc7eb84c923936`; they are not guarantees about later
commits. It is a developer reference for deciding what is safe to clean up,
what needs deeper design work, and which contracts must not move casually.

The audit itself was read-only. The checkout already contained unrelated edits
before the audit began; those edits were not reviewed as if they were audit
changes and were not modified. The behavior-neutral cleanup described in
`Applied behavior-neutral cleanup` was performed afterward.

## Executive summary

The 2026-08-31 cleanup candidates remain applied on the selected `dev` snapshot.
The QML CI and plan-index claims have changed since the original audit: CI now
runs QML behavior tests, and both documentation indexes now say that no active
plans are listed. The installed updater and package layout are separate from
those checks.

| Prior finding | Status | Current evidence |
| --- | --- | --- |
| Unused CLI helpers, tracked bytecode, and QML tests in installed payload | Resolved | Current source no longer contains the helpers or tracked bytecode; `install.sh` and its package test exclude `qml/tests/`. |
| QML behavior tests absent from hosted CI | Resolved | `verify-bundled-backend.yml` runs the 11 files in `qml/tests/` on pushes and pull requests to `dev` and `main`. |
| Documentation indexes disagree about active plans | Resolved | `docs/README.md` and `docs/plans/README.md` both say no active plans are listed. |
| Preview detached-work timing observation | Resolved as a test-only timing adjustment; historical | Commit `0922370` widened a timing assertion. It changed a test, not product behavior, and does not prove a Preview defect. |
| Demo cleanup ownership | Resolved in selected source; tracker remains open | Commit `bed2993` and approved spec [#046](../../specs/046-demo-close-ownership/spec.md) add safe path ownership checks; GitHub [issue #46](https://github.com/prettyletto/omagen/issues/46) remains open. |
| Missing active-session marker | Remaining safety behavior | Approved policy [#047](../../specs/047-recovery-marker-policy/spec.md) and [ADR-0007](../adr/0007-missing-active-session-marker-policy.md) define the policy; open [issue #59](https://github.com/prettyletto/omagen/issues/59) owns implementation. Current cleanup still removes orphan session records when no active marker exists. |
| GLSL/QSB artifact provenance | Remaining compiler-provenance gap | Source and QSB hashes are checked by `scripts/verify-shader-provenance.py`; the QSB compiler version and rebuild recipe are still not recorded. |
| Architecture refactor/test opportunities | Remaining or uncertain; exploratory | The sections below distinguish concrete evidence from ideas that need a separate issue and approved specification before implementation. |

The local `scripts/v1-check.sh` gate runs `qmllint` syntax checks when
available; it does not run the QML behavior suite. Hosted `verify-bundled-backend.yml` uses
QtTest under Xvfb. At this snapshot the QML suite contains 11 files. The
original audit's seven-file count and the issue's earlier 13-file count refer
to other snapshots.

The two plan-index files do not need edits in this refresh because they already
agree. The original package-coverage percentages are historical and are not
repeated as current measurements. The current architecture checker reports
three size warnings; their exact values are recorded in the dated section
below.

## Contracts to preserve

Before changing any module, read the route in [`AGENTS.md`](../../AGENTS.md),
the relevant recipe under [`docs/agents/recipes/`](../agents/recipes/), and the
current architecture document under [`docs/architecture/`](../architecture/README.md).

The following contracts are load-bearing:

- The durable backend session record is authoritative for baseline capture,
  rollback, interrupted Apply state, and recovery. QML is a view and request
  coordinator, not a second durable authority.
- Apply, Cancel, Quit, recovery, Preview cleanup, and Demo cleanup must prove
  Omagen ownership before removing resources. User theme files, native
  `shell.json`, Hyprland state, and backgrounds are not Omagen-owned unless a
  session transaction recorded exact ownership.
- The six-variant palette and generation semantics, colorspace behavior, and
  contrast enforcement are protected contracts.
- QML must use the existing Go JSON wire contract. Command names, argv order,
  JSON fields, stdout/stderr behavior, and exit codes are compatibility
  surfaces.
- `pretty.omagen` is the overlay/bar-widget plugin and `pretty.omagen.bar` is
  the full bar plugin. Their manifests and ownership remain separate.
- Omarchy/Quattro owns native shell and widget layout. Omagen's bar, runtime
  bridge, and shell effects are additive or explicitly opted into.

## Current architecture map

The backend is the durable execution side. The CLI is an adapter that parses
argv, constructs dependencies, invokes a domain module, and writes the stable
JSON/exit contract.

| Area | Primary modules | Maintainer concern |
| --- | --- | --- |
| Palette | `imageanalysis`, `colorspace`, `palette`, `contrast` | Preserve deterministic colors and semantic contrast. |
| Generation | `generation`, `theme`, `terminaltheme` | Keep six variants and generated-file ownership stable. |
| Lifecycle | `session`, `preview`, `apply`, `cleanup` | Preserve durable authority, ownership markers, and recovery ordering. |
| Native integration | `omarchy`, `runtime` | Keep native theme transaction and post-commit adapters distinct. |
| Demo | `demo` | Resolve capabilities, own only session Demo resources, and clean up safely. |
| QML seam | `qml/gateways`, `qml/services` | Preserve the Go command wire contract. |
| QML state | `qml/controllers`, `qml/state`, `Omagen.qml` | Controllers own operation state; the composition root owns routing and wiring. |
| Bar | `bar`, `OmagenBar.qml`, `OmagenBarWidget.qml`, `barprofile` | Preserve the full-bar vs bar-widget split and Quattro ownership. |
| Installed-theme editing | `themeedit`, `ThemeGateway.qml`, `ThemeEditController.qml` | Keep stock/user precedence and managed-scope ownership explicit. |

The installed-theme editing workflow is implemented and has a contract in
[`theme-edit.md`](../architecture/contracts/theme-edit.md). It is routed as
the `theme-edit` context in `docs/agents/context-map.yaml`; start with its
recipe and inspect the direct callers listed above.

## Applied behavior-neutral cleanup

**Status: Resolved on the selected `dev` snapshot.** The following audit
findings remain applied:

- Removed the unused `parseRetintOptions` helper and its obsolete test-only
  coverage. The active `parseStudioOptions` path, including the `--apps` alias,
  remains covered.
- Removed the unused `runSession` forwarding wrapper and updated tests to call
  the dependency-aware handler directly.
- Removed the tracked Python bytecode artifact and added `__pycache__/` and
  `*.pyc` ignore rules.
- Kept `qml/tests/` in the source checkout while excluding it from the
  production plugin payload copied by `install.sh`.
- Rebuilt `bin/omagen` and `bin/omagen-studio` from the updated sources so the
  checked-in artifacts still satisfy the repository provenance contract.

These changes remove maintenance noise without changing the active CLI wire
contract or runtime QML behavior. The following sections distinguish remaining
work from historical observations and exploratory design ideas.

## Confirmed cleanup candidates from the 2026-08-31 audit

**Status: Resolved.** These items were confirmed by repository search and
applied in the selected source snapshot. The details below are historical
evidence for those changes, not new cleanup requests.

These were confirmed by repository search, not guesses about code that merely
looked old. They are retained here as the evidence behind the applied changes
and as a pattern for future cleanup. Any similar cleanup should still be made
in a separate change with focused tests and a fresh full validation run.

### Unused CLI helpers

The former `parseRetintOptions` helper in
[`backend/internal/cli/preview_cmd.go`](../../backend/internal/cli/preview_cmd.go)
had no production caller. The active path uses `parseStudioOptions`, which
already handles the current `--run`, `--apps`, and `--skip` options plus scope,
wait, hook, color, and style options. At audit time, its remaining callers were
tests.

The former `runSession` wrapper in
[`backend/internal/cli/session_cmd.go`](../../backend/internal/cli/session_cmd.go)
only forwarded to `runSessionWithDependencies`; production dispatch called the
dependency-aware function directly. At audit time, the remaining callers were
tests.

The applied change used this safe approach:

- first preserve the active parser's `--apps` alias and all error behavior;
- update or move tests before deleting a wrapper;
- run focused CLI tests, then the full Go and package checks;
- do not move command parsing into a domain module: the CLI adapter is the
  correct seam for argv grammar.

### Tracked generated bytecode

The tracked artifact `bin/__pycache__/omagen-file-selectcpython-314.pyc`
was not referenced by the installer or runtime. The source
script, [`bin/omagen-file-select`](../../bin/omagen-file-select), is the runtime
input. The artifact was removed in the cleanup change, and `__pycache__/` and
`*.pyc` are now in the repository ignore rules.

### QML test payload in installed packages

At the time of the original audit, [`install.sh`](../../install.sh) copied the
seven files then under `qml/tests/` into the installed plugin. The current
source snapshot contains 11 QML test files. The installer now removes
`qml/tests/` from the installed payload, and
[`scripts/test-install-command.sh`](../../scripts/test-install-command.sh)
asserts that the directory is absent after installation. The tests remain in
the source checkout for CI.

This is packaging maintenance rather than dead source code: the tests remain in
the source checkout and are excluded from installation. The installer test
makes that package boundary explicit.

## Suspicious, but not proven dead

Do not delete these from a static audit alone. The statuses below are current
for the selected snapshot.

### GLSL sources beside compiled QSB files

**Status: Remaining provenance gap.** Source/QSB pairs are now hash-locked and
checked by the local gate, but the compiler version and reproducible build
command are still not recorded.

[`qml/components/glitch.frag`](../../qml/components/glitch.frag) and
[`qml/components/glitch.vert`](../../qml/components/glitch.vert) are not loaded
directly; runtime QML loads the paired `.qsb` files. The GLSL files may still be
the intended source of truth. Keep them as source; do not treat hashes as proof
that they can be rebuilt without the matching Qt Shader Baker version. The
checked pair list is in [`docs/shader-provenance.json`](../shader-provenance.json)
and the verifier is [`scripts/verify-shader-provenance.py`](../../scripts/verify-shader-provenance.py).

### Test-only packages and bundled binaries

**Status: Resolved as intentional package structure.**

`internal/contract` and `internal/testenv` are test-only support packages. They
remain in the source checkout because they protect service contracts and
isolated filesystem behavior; they are not runtime plugin payload. Empty
command directories and bundled binaries are not evidence of dead production
behavior. Check callers and packaging before removing any of them.

## Architecture opportunities

The architecture skill's vocabulary is intentional here: a module is deep when
its interface provides substantial leverage over a concentrated implementation.
Use the deletion test before extracting anything: if deleting a module causes
the same complexity to reappear across several callers, the seam is earning
its keep.

### Strong: deepen candidate materialization

**Status: Remaining exploratory opportunity.** No shared candidate
materialization module was identified on this snapshot. This is not a current
behavior defect or approved refactor; open a separate issue/spec before making
the change.

Generation and Preview each materialize most of the same candidate files:

- [`backend/internal/generation/job.go`](../../backend/internal/generation/job.go)
- [`backend/internal/preview/service.go`](../../backend/internal/preview/service.go)
- [`backend/internal/theme/shell.go`](../../backend/internal/theme/shell.go)
- [`backend/internal/theme/hyprland.go`](../../backend/internal/theme/hyprland.go)

The repeated concern includes colors, shell files, Bar profile/spec, runtime
metadata, Hyprland output, Look & Feel, terminal metadata, and backgrounds.
The behavior-preserving direction is a shared internal candidate-materialization
module with characterization tests for file sets, bytes, ordering, and cleanup.
Individual writers can remain behind their current seams. The goal is locality
and one source of truth, not a new public bounded context.

### Worth exploring: deepen the CLI style grammar

**Status: Remaining exploratory opportunity.** The two CLI adapters still
parse overlapping style inputs. Preserve current argv, precedence, errors, and
exit codes unless a separate approved specification changes them.

[`generation_cmd.go`](../../backend/internal/cli/generation_cmd.go) and
[`session_cmd.go`](../../backend/internal/cli/session_cmd.go) parse overlapping
Shell, Desktop, Bar, animation, Look & Feel, terminal, profile, spec, override,
and harmony options.

Extract a CLI-local parser module only after capturing exact flag precedence,
aliases, malformed-input behavior, usage text, and exit code `2`. Keep
command-specific validation, usage strings, response formatting, and lifecycle
invocation at the outer CLI seam. Do not move argv grammar into `session` or
`generation`.

### Worth exploring later: separate style policy from durable session state

**Status: Uncertain design opportunity.** The model still holds style
documents, but no concrete second adapter or consumer currently justifies an
extraction.

`session` correctly owns durable identity, baseline, Apply phase, and recovery,
but its model also owns many Shell, Desktop, Animation, Look & Feel, Bar, and
terminal style definitions. This is a coupling leak, not a reason to weaken
ADR-0001. Consider an internal style module only when there is a concrete second
adapter or consumer and characterization tests protect persisted records.

### Worth exploring: QML state ownership and controller tests

**Status: Remaining testing opportunity with partial CI coverage.** Hosted CI
runs 11 QML test files, including Apply, Demo, and Preview controller tests.
That suite does not prove every complete frontend-to-backend lifecycle path.

`Omagen.qml`, `SessionState.qml`, and feature controllers currently carry
overlapping session, style, busy, Demo, Apply, and route state. The existing
split is documented, but not structurally enforced.

Classify each value as one of:

- durable backend mirror;
- staged style document;
- controller operation state; or
- derived route state.

Add focused fake-backend tests only for unverified controller behavior such as
Cancel, Quit, recovery, and stale responses. Extract a state model only where
it creates a real seam with a small interface and better tests; do not split
files just to lower a line-count warning.

### Worth exploring: prove the runtime/bar ownership sequence

**Status: Uncertain verification gap.** Package-level tests exist, but the
targeted search for this refresh did not identify one test proving the complete
sequence. This is not evidence of a current product defect; record a separate
issue and approved specification before changing lock or snapshot ordering.

Unit tests cover pieces of Apply, runtime, and bar-profile restoration. A
single end-to-end test of the original `shell.json` through Preview, owned
runtime activation, Apply, and later Cancel/recovery was not identified in the
targeted search.

### Speculative: private seams inside `omarchy`

**Status: Uncertain/speculative; no extraction is approved.**

`omarchy.Client` is not shallow: deleting it would spread native command,
locking, timeout, logging, rollback, and restoration semantics across several
callers. Do not create a new public bounded context now. If maintenance pressure
grows, private seams for catalog discovery, theme-set transaction execution,
background restoration, and terminal reload synchronization may improve
locality. ADR-0005's parity conditions still apply.

## Safety and lifecycle findings

The snapshot separates historical observations from remaining implementation
work. Behavior changes still need their own issue and approved specification.

### Preview detached-work timing

**Status: Resolved as a test-only timing adjustment; historical observation.**
The original audit saw a timing-sensitive failure in `internal/omarchy` around
an optional post-commit adapter. Commit `0922370` changed the test delay and
assertion window; it did not change product behavior. The observation does not
establish a deterministic Preview defect. Any future investigation should use a
controlled adapter that spawns grandchildren and inherits stdout/stderr, and
cover Preview and Apply with `--run`, `--skip`, `--wait critical`, and
`--wait full` before proposing behavior changes.

### Demo cleanup ownership proof

**Status: Resolved in source; tracker issue remains open.** Commit `bed2993`
adds path ownership checks and tests under approved specification
[#046](../../specs/046-demo-close-ownership/spec.md). GitHub [issue #46](https://github.com/prettyletto/omagen/issues/46)
is still open at this snapshot, so source and tracker state should not be
conflated.

### Prepared session without the active marker

**Status: Remaining behavior implementation.** Approved policy is recorded in
[#047](../../specs/047-recovery-marker-policy/spec.md) and
[ADR-0007](../adr/0007-missing-active-session-marker-policy.md). Open GitHub
[issue #59](https://github.com/prettyletto/omagen/issues/59) owns implementing
that policy. Current cleanup can still remove orphan session records when no
active marker is loaded; this documentation refresh does not change that
behavior.

## Test and validation baseline

Use the temporary cache in managed or restricted environments:

```sh
cd backend
GOCACHE=/tmp/omagen-gocache go test ./...
GOCACHE=/tmp/omagen-gocache go test -race ./...
GOCACHE=/tmp/omagen-gocache go vet ./...
```

From the repository root, the canonical package gate is:

```sh
GOCACHE=/tmp/omagen-gocache ./scripts/v1-check.sh
```

The gate covers formatting, architecture/context checks, documentation links,
Go tests, race tests, vet, bundled backend provenance, CLI smoke commands,
manifest/version consistency, required files, Demo assets, symlink rejection,
and QML syntax when `qmllint` is installed.

### Current evidence (2026-12-04)

This refresh verified the selected `origin/dev` snapshot at
`6fba1a54d8cbec0b8cc1a1322ccc7eb84c923936`:

- `scripts/architecture-check.sh`: passed with three size warnings, listed
  below.
- Documentation link and context-integrity checks: passed.
- `.github/workflows/verify-bundled-backend.yml` runs the 11 QML behavior-test files under
  QtTest and Xvfb on `dev` and `main` pushes and pull requests.
- Local `scripts/v1-check.sh` runs QML syntax lint with `qmllint` when
  available; it does not invoke `qmltestrunner`.
- QML behavior tests were not run locally for this refresh. Their current
  validation evidence is the hosted CI job, not a local desktop run.

The Go unit, race, vet, and QML lint results recorded by the 2026-08-31 audit
are historical and were not rerun for this documentation change. The old
package-coverage percentages are omitted because no current coverage run was
made; they should not be used as current prioritization data.

## Size warnings are review prompts

On the selected `dev` snapshot, checked 2026-12-04, the architecture checker
reports:

- `Omagen.qml` — 2,091 lines;
- `qml/components/AdvancedStyleEditor.qml` — 1,095 lines;
- `qml/components/ShellLab.qml` — 842 lines;

These warnings do not authorize a split. Before extracting a module, record:

1. the caller/callee seam and its interface;
2. state ownership and signal/argv preservation;
3. the contract tests that protect the seam;
4. the manual validation required for UI, lifecycle, or native integration;
5. why the extracted module has more depth and locality than the original.

The relevant check is [`scripts/architecture-check.sh`](../../scripts/architecture-check.sh),
which intentionally reports warnings rather than failing the gate.

## Developer documentation backlog

Current status on the selected snapshot:

- **Remaining, conditional maintenance:** Keep the `theme-edit` recipe and CLI
  reference aligned when the backend command or QML gateway contract changes;
  no current contradiction was found in this refresh.
- **Resolved:** QML behavior tests are distinguished from `qmllint` in this
  guide and their hosted QtTest/Xvfb job is documented above.
- **Resolved:** docs CI validates links and builds the book for the configured
  `dev` and `main` branch events.
- **Remaining:** Record the QSB compiler version and reproducible shader build
  command alongside the existing source/artifact hash checks.
- **Resolved:** the lifecycle architecture contract explains the native/runtime
  transaction lock relationship and critical versus post-commit work.
- **Resolved:** the packaging release recipe contains the checklist for source
  changes, deterministic rebuilds, bundled executables, manifest/version
  consistency, package validation, and promotion among `nightly`, `dev`, and
  `main`.

## Follow-up boundaries

1. Implement the approved missing-marker policy under [issue #59](https://github.com/prettyletto/omagen/issues/59)
   with its own behavior tests and validation.
2. Give exploratory materialization, CLI grammar, QML state ownership, and
   lifecycle-test opportunities separate issues and specifications before
   implementation.
3. Investigate the uncertain complete runtime/bar sequence before proposing
   changes to lock or snapshot ordering.

The resolved cleanup, test timing, and Demo ownership findings are retained as
evidence, not as new work requests. Existing approved work and open issue state
are linked above so contributors can follow the right owner.
