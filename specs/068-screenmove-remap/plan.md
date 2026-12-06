# Implementation Plan: Omarchy 4.6 Full Bar Startup Compatibility

**Branch**: `codex/issue-68-screenmove-remap` | **Date**: 2026-12-04 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/068-screenmove-remap/spec.md`

## Summary

Remove Omagen's dependency on the `ScreenMoveRemap` type removed in Omarchy 4.6. Preserve the old monitor-move workaround for Hyprland versions before 0.57 using a small Omagen-owned guard, and disable that guard on Hyprland 0.57 and newer. Keep the native-clone and replacement-surface behavior aligned, add automated regression coverage, and document the private version checks.

## Technical Context

**Language/Version**: QML with Qt 6; JavaScript for the version policy; Python 3 for repository checks

**Primary Dependencies**: Quickshell, Omarchy shell QML modules, `hyprctl` already required by the desktop session

**Storage**: N/A

**Testing**: QML behavior tests for version parsing, focused Python source-contract check, Qt 6 `qmllint`, full `scripts/v1-check.sh`, and interactive validation in private `agent-desktop` sessions

**Target Platform**: Supported Omarchy versions using Hyprland before 0.57 and Omarchy 4.6 using Hyprland 0.57 or newer

**Project Type**: Linux desktop plugin

**Performance Goals**: Keep the old 50 ms unmap/remap pulse only for versions that need it; avoid forced surface unmapping on Hyprland 0.57 and newer

**Constraints**: Do not change manifests, persisted BarSpec values, shell configuration ownership, or the separate `pretty.omagen` launcher product. Do not reference the removed `qs.Ui.ScreenMoveRemap` type.

**Scale/Scope**: Two full-bar QML surface implementations, one shared version policy and guard, two automated regression checks, package-gate integration, two documentation updates, and native-clone maintenance evidence

## Constitution Check

- **Issue-linked delivery**: Pass. GitHub issue #68 exists and this branch is based on `origin/dev`.
- **Specification-first**: Pass. The revised cross-version scope, no-clarification outcome, plan, and tasks precede implementation.
- **Bounded compatibility change**: Pass. Only full-bar surface loading and monitor-move compatibility change; no Go or JSON contracts change.
- **Regression verification**: Pass. QML behavior tests cover 0.56/0.57 policy outcomes; a source-contract script guards against reintroducing the removed host type and checks the two surface bindings.
- **Private UI testing**: Pass. Interactive testing uses private desktop sessions only. The maintainer's current session receives the verified local fix after private validation; it is not used as a test environment.
- **Controlled release**: Pass. The branch targets `dev`; no release branch or stable `main` change is part of this issue.

## Research Summary

See [research.md](research.md). Omarchy's merged PR #17229 removed the type after Hyprland 0.57 fixed layer-surface monitor movement. Hyprland before 0.57 still needs the old remap workaround, so Omagen will use a local guard gated by one startup version probe.

## Design and Test Plan

| Requirement | Change | Verification |
| --- | --- | --- |
| FR-001 / SC-001 | Remove host `ScreenMoveRemap` usage from `BarSurface.qml` and `NativeBarClone.qml` | Static regression check, Qt 6 lint, private Omarchy 4.6 startup and log review |
| FR-002 | Keep native-clone suppression, replacement-surface selection, and hidden/exclusive-zone behavior | Source-contract assertions and private startup smoke |
| FR-003 / SC-002 | Parse `hyprctl version -j` once in the bar root and gate the local monitor-move guard at 0.57 | QML behavior tests for 0.56, 0.57, newer, malformed JSON, failed-command output, disabled-on-unknown policy, and warning results |
| SC-003 | Verify monitor movement in both supported compositor generations when environments are available | Private 4.6 session; private pre-0.57 session if available; document any unavailable check |
| FR-004 / SC-004 | Add a source-contract script and invoke it from the package gate | Focused script and full `scripts/v1-check.sh` |
| FR-005 | Add `qml/tests/tst_OmarchyMoveCompatibility.qml` | Qt 6 QML behavior suite used by `.github/workflows/quality.yml` |
| FR-006 / SC-005 | Apply the verified branch to the maintainer's current session after private tests | Documented local development installer and shell restart complete; do not test or diagnose through the live session |
| FR-007 / SC-006 | Record the upstream removal and supported-version verification route | Native-clone contract, private desktop guide, and testing skill review |
| Vendor clone maintenance | Record the upstream `ScreenMoveRemap` removal and Omagen's compatibility adaptation | Review `docs/architecture/contracts/quattro-native-clone.md` in diff |

## Project Structure

### Documentation

```text
specs/068-screenmove-remap/
├── spec.md
├── clarifications.md
├── research.md
├── plan.md
├── quickstart.md
├── tasks.md
├── consistency.md
└── checklists/requirements.md
```

### Source and validation files

```text
OmagenBar.qml                              version probe and shared policy value
BarSurface.qml                             replacement surface guard
NativeBarClone.qml                         native-clone guard binding
bar/MonitorMovePolicy.js                   Hyprland version policy
bar/MonitorMoveGuard.qml                   legacy monitor remap behavior
qml/tests/tst_OmarchyMoveCompatibility.qml version policy behavior tests
scripts/test-omarchy-46-bar-startup.py      removed-type and binding regression check
scripts/v1-check.sh                         package-gate integration
docs/development/ui-testing.md             private runtime test guidance
skills/testing-omagen/SKILL.md              private runtime test guidance
docs/architecture/contracts/quattro-native-clone.md vendor-clone change record
```

**Structure Decision**: Keep one version probe in the Omagen bar root and pass the result to the native clone and replacement surface. Put only the old monitor-specific timers and screen connections in a local guard; do not depend on Omarchy's removed module.

## Risks and Manual Validation

- The version probe reads JSON from `hyprctl version -j`. It accepts the `version` field, with `tag` as a fallback for builds that omit `version`. The guard stays disabled until a valid version below 0.57 is parsed; command failure or malformed output leaves bar startup unaffected, keeps forced remapping disabled, and emits a warning. Because this is one startup probe, a pre-0.57 host with a failed probe needs a shell restart before the legacy workaround can become active.
- Static tests cannot prove the real shell chooses the Omagen plugin. The private 4.6 startup check remains required.
- A pre-0.57 desktop may not be available in this environment. If unavailable, QML behavior tests establish the version policy, and the exact live monitor-move gap must be recorded.
- The verified local branch will be installed into the maintainer's current live session only after private validation, as explicitly requested; that session is not used for testing.

## Complexity Tracking

No new dependency or persistent data contract. The compatibility guard is justified by preserving the existing supported pre-0.57 behavior while removing the 4.6 load failure.
