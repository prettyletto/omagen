# Research: Repository Health Evidence Refresh

## Selected baseline

- `origin/dev` was fetched at work start and resolved to `6fba1a54d8cbec0b8cc1a1322ccc7eb84c923936`.
- GitHub issue #45 (Spec Kit adoption) is closed and its native scaffold and skills are present on this baseline. The repo pins Spec Kit 1.4.5.
- No `.specify/extensions.yml` is present; native Spec Kit extension hooks are therefore skipped.

## Current documentation and CI evidence

- `docs/README.md` says there are no active plans in this branch. `docs/plans/README.md` independently says there are no active implementation plans; the current tree has only those two index/readme files and no active plan documents. The plan-index conflict in the issue's older evidence is resolved on this baseline; no index edit is needed.
- `.github/workflows/quality.yml` runs the `qml-behavior` job on pushes and pull requests targeting `dev` and `main`. It installs Qt 6 test tools and Xvfb, then runs `qmltestrunner -input qml/tests` under a virtual display.
- The current `qml/tests/` tree contains 11 QML test files. The issue's cited count of 13 and the August audit's count of 7 are both historical for other snapshots.
- `scripts/v1-check.sh` invokes `qmllint` when present. It does not run `qmltestrunner`; hosted QML behavior tests and local syntax lint must not be described as the same check.
- `quality.yml` also runs documentation checks on the same branch events, including link validation and `mdbook build`. The earlier backlog request to add documentation CI is resolved on this baseline.

## Prior audit findings and current status

| Prior finding | Current status | Evidence and limits |
| --- | --- | --- |
| Unused CLI helpers and forwarding wrapper | Resolved | The audited `parseRetintOptions` and `runSession` wrapper identifiers are absent from current source. |
| Tracked Python bytecode | Resolved | No tracked `bin/__pycache__` artifact remains; ignore rules cover Python bytecode. |
| QML tests copied into installed payload | Resolved | `install.sh` removes `qml/tests`; `scripts/test-install-command.sh` asserts the installed package lacks that directory. The source checkout has 11 tests. |
| Candidate materialization duplication | Remaining exploratory opportunity | Generation and Preview still own separate materialization paths; no shared candidate-materialization module was found. This is an architecture opportunity, not a current behavior defect. |
| Shared CLI style grammar | Remaining exploratory opportunity | `generation_cmd.go` and `session_cmd.go` continue to parse overlapping style inputs. Any extraction requires a separate issue/spec and compatibility characterization. |
| Style policy and durable session model coupling | Remaining design question | Session records still contain multiple style documents. No concrete second adapter or approved extraction scope is identified. |
| QML controller tests | Remaining (partial coverage) | CI now runs 11 QML QtTests, including Apply, Demo, and Preview controllers. The suite does not establish every full lifecycle flow from QML through native desktop mutation. |
| Runtime/bar ownership sequence integration test | Uncertain | A targeted search found package-level tests for bar-profile restoration and runtime adapters, but no single test was identified that proves the full original-shell → Preview → runtime → Apply → Cancel/recovery sequence. Treat this as a testing opportunity, not evidence of a current defect; no separate tracking issue was found. |
| Private seams inside `omarchy.Client` | Speculative | No concrete second consumer or bounded extraction is identified; retain as a future design consideration only. |
| GLSL/QSB provenance | Remaining (partial provenance) | `docs/shader-provenance.json` locks hashes for both GLSL/QSB pairs, and `scripts/verify-shader-provenance.py` checks them in `v1-check`. The lock asks for qsb/Qt version in release provenance, but no compiler version or reproducible QSB command is recorded in the current lock/workflow. |
| Test-only packages and bundled binaries | Resolved as intentional package structure | Test support remains under `internal/`; the two checked-in runtime binaries are deliberate and the package gate verifies backend provenance. Neither is evidence of dead code. |
| Preview detached-work timing observation | Resolved as test-only timing adjustment; historical evidence | Commit `0922370` changes the fake child delay from 500 ms to 1 s and the assertion limit from 400 ms to 750 ms. It changes a test only; this does not prove a production Preview defect or a product-code fix. |
| Demo cleanup ownership | Resolved in selected dev source; issue tracker remains open | Commit `bed2993` adds session-rooted ownership checks and refusal/cleanup tests, with approved `specs/046-demo-close-ownership/spec.md`. GitHub issue #46 remains open and must not be described as closed. |
| Missing active-session marker behavior | Remaining safety behavior | Issue #47 is closed with approved policy in `specs/047-recovery-marker-policy/spec.md` and ADR-0007. Open issue #59 owns implementation and requires its own approved spec. Current cleanup still removes valid non-active session directories when no marker is present, and Begin only checks marker presence. |
| Documentation-only CI validation | Resolved | `quality.yml` includes a documentation job for `dev` and `main` pushes and pull requests; the workflow has no path filter that would exclude docs-only changes. |
| Runtime/native transaction lock explanation | Resolved | `docs/architecture/lifecycle.md` describes critical lock scope and the delayed/post-commit work boundary. |
| Release checklist for source, binaries, manifests, validation, and promotion | Resolved | `docs/development/release-process.md` contains an explicit promotion checklist for both manifests, backend ping, deterministic binaries, and release evidence. |
| Theme-edit recipe/CLI alignment | Remaining (conditional maintenance) | The current theme-edit recipe and CLI reference exist. Keep them aligned when that command contract changes; no present contradiction was identified in this refresh. |

### Markerless-session source evidence

On the selected baseline, `session.Service.Begin` checks only whether the active marker exists. When it is absent, Begin may continue. `cleanup.Service.cleanupSessions` iterates every valid non-active session record and removes its session directory; when no active marker is loaded, valid orphan records are not protected. This is the behavior issue #59 is intended to change. The current comment in `backend/internal/session/active_store_test.go` incorrectly states that #59 recovery behavior is already implemented and tested; the refresh will correct that comment without changing code behavior.

## Historical measurements and current snapshot

- The original Go test, race-test, vet, QML lint, and coverage results were recorded during the 2026-08-31 audit. They are not current results for the 2026-12-04 refresh.
- The old Go package coverage percentages are not carried forward as current metrics; no new coverage run is in scope.
- Current `scripts/architecture-check.sh` passes architecture/context and relative-link checks with three size warnings: `Omagen.qml` 2,091 lines, `AdvancedStyleEditor.qml` 1,095 lines, and `ShellLab.qml` 842 lines. These are review prompts, not errors.
- The prior local Qt test runner failure due to a display/GTK environment is historical. The current hosted workflow provides Xvfb, but no QML behavior-test run is claimed for this documentation refresh.

## Decisions

1. Use the exact fetched `origin/dev` SHA as the evidence snapshot; do not generalize the current state to later commits.
2. Preserve the plans indexes because they now agree and show no active plans.
3. Retain August test results only as historical context, remove the stale coverage table, and date the current size-warning counts.
4. Link the remaining marker policy behavior to open #59 and the approved #47 policy package; do not imply #59 has been implemented or approved for behavior changes.
5. Correct the misleading unit-test comment as a non-behavioral documentation fix. Do not alter session cleanup or recovery behavior.
6. Keep untracked architecture opportunities explicitly exploratory. Do not create new behavior issues or approve refactors as part of this documentation refresh.
