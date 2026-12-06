# Implementation Plan: Reproducible Private Desktop Release Runs

**Branch**: `codex/issue-72-reliable-private-desktop` | **Date**: 2026-12-05 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/072-reliable-private-desktop/spec.md`

## Summary

Add one zsh-driven private release run entry point and supporting fixtures, evidence, and guidance. It stages an exact candidate alongside real Omarchy/Quickshell in an isolated private session, validates plugin identity, input and actual portal readiness before dependent flows, runs a versioned scenario matrix, preserves evidence, and performs exact-session cleanup on every exit. Environment prerequisites and confirmed product defects remain separately classified.

## Technical Context

**Language/Version**: zsh for entry point/orchestration; Python or existing repository test tooling only where it fits current scripts

**Primary Dependencies**: `agent-desktop` private sessions, installed Omarchy shell/Quickshell, Hyprland, private D-Bus and document portal; repository fixtures and both Omagen manifests

**Storage**: Per-run private HOME/XDG/runtime plus a run artifact directory for metadata, logs, screenshots, and structured result records

**Testing**: Focused runner checks and fixture validation; existing Qt/QML and Go tests as relevant; `GOCACHE=/tmp/omagen-gocache ./scripts/v1-check.sh`; private real desktop scenarios on supported runtime matrix

**Target Platform**: Linux private desktop; Omarchy 4.6 / Hyprland 0.57+ and separately provisioned pre-0.57 matrix

**Project Type**: Desktop plugin test/release tooling and operational documentation

**Performance Goals**: Readiness report before launching any dependent flow; bounded per-case timeout and cleanup

**Constraints**: No live desktop or host service/config mutation; no user files; no unsafe global input or broad process kills; separate plugin manifests; actual portal evidence required for native claim; `NoNewPrivs` observed and documented; no remote release operation

**Scale/Scope**: One entry point, deterministic readiness/fixture checks, result schema, supported runtime matrix, and focused docs/automation updates

## Constitution Check

- Issue and specification precede implementation: pass; issue #72 is open.
- Human approval before implementation: granted by the maintainer on 2026-12-06.
- Private isolation and ownership-aware cleanup: required. Every started session must be stopped by its exact ID and owned process group, including failure/timeout paths.
- Existing plugin identities and Omarchy ownership: preserve `pretty.omagen` and `pretty.omagen.bar` separately; do not rewrite user shell config or native user data.
- Testable acceptance and alternate evidence: pass; native input and portal gates have observable effects, while unavailable runtime cells remain incomplete.
- Release accountability: no deployment, promotion, push, or release decision is part of this issue.

## Research Summary

See [research.md](research.md). Existing evidence from 2026-12-04 shows Omarchy 4.6.0 / Hyprland 0.57.2 startup, but keyboard setup input did not work, pointer click proof failed, portal FUSE failed, and release flows were not validated. Require active-plugin IPC identity (`pretty.omagen.bar.active`), not the shared `omarchy-bar` layer name. Separate actual portal and input evidence from simulations. Provision pre-0.57 independently.

## Design and Test Plan

| Requirement | Planned change | Verification |
| --- | --- | --- |
| FR-001–003 / SC-001 | Add a single entry point and run manifest that stage exact SHA, isolated session, stock private config, synthetic fixtures, and both separate packages | Focused CLI/runner checks; inspect manifest paths, hashes, runtime versions, isolation identifiers, and fixture list in a disposable run |
| FR-004 | Add active plugin readiness assertion using private `shell listPlugins` and `pretty.omagen.bar.active == true`; inspect layers and fallback | Runner fixture tests for active/inactive/missing IPC; private live assertion for bar identity |
| FR-005 / SC-002 | Add control and Omagen keyboard and pointer probes with observable expected-state changes; require passing isolated click fixture | Prove each route separately; inspect logs/screenshots and exact target state; movement-only pointer is fail |
| FR-006–007 / SC-003 | Add real document portal readiness through Omagen chooser and returned URI; stop dependent flows when unavailable; document FUSE-capable isolated VM/runner alternative | Native case requires URI round-trip and loaded fixture. Mock/direct URI case reports fallback only. Validate fail-closed readiness gating |
| FR-008 / SC-005 | Define Omarchy 4.6 / Hyprland 0.57+ and pre-0.57 cells as independent provisioned runtimes | Run both private cells where available; unavailable cell reports `INCOMPLETE`, never pass by inference |
| FR-009 / SC-004 | Add per-case results for setup, Preview/restore, disposable Apply, Demo cleanup, interrupted recovery, install/upgrade/uninstall/rollback | Verify expected-state assertions, result metadata, logs/screenshots, and cleanup for each case |
| FR-010 | Make cleanup unconditional, session-scoped, ownership-aware, and artifact-preserving | Inject setup, scenario, timeout, and interruption failures; verify exact session/process group stops and unrelated process/resources remain untouched |
| FR-011 | Record `NoNewPrivs` and document its effect on privilege-escalating tools | Check run metadata and guidance; assert no step modifies the host/session setting |
| FR-012–013 / SC-006 | Separate package gates from live results; use fail-closed summary and defect/environment routing | Unit/source checks for report aggregation; run local package gate; review incomplete statuses and follow-up evidence |

**Fail-closed result model**: Per-run cases use `PASS`, `FAIL`, `BLOCKED`, `NOT_RUN`, or `INCOMPLETE`. A prerequisite failure marks dependent flows `BLOCKED`; independent cases may proceed only when safe. Overall desktop evidence is `PASS` only when all required readiness gates and matrix cells/cases pass. Missing runtime, portal, input support, IPC identity, or evidence is `INCOMPLETE`/`BLOCKED`, never implicit pass. Repository package checks are reported separately.

**Input diagnostic order**: prove keyboard and pointer fixtures against a private control, then the same input route against Omagen. A failed control indicates an environment/injector issue; a passing control but failed Omagen interaction indicates a target focus/accessibility/product issue requiring diagnosis. A pointer that only moves fails the click fixture. Confirm button focusability and current focus before attributing a keyboard failure to the injector.

**Project Structure**

```text
scripts/private-desktop-release-run.zsh       # one orchestrated entry point
scripts/private-desktop/                       # readiness, evidence, cleanup helpers if needed
fixtures/private-desktop/                      # synthetic images and deterministic control fixtures
specs/072-reliable-private-desktop/            # specification, matrix, and evidence protocol
skills/testing-omagen/SKILL.md                 # concise workflow routing/update
docs/development/ui-testing.md                # operator procedure and recorded gap format
```

**Structure Decision**: Keep session orchestration in one user-facing entry point. Split small internals only where isolated tests or ownership boundaries require it. Reuse the existing `agent-desktop` session contract; do not build another compositor/session manager. Put test assets in repository fixtures, never user files. Keep docs aligned with the entry point and evidence schema.

## Evidence Matrix

| Case group | Required cell | Required proof | If unavailable/fails |
| --- | --- | --- | --- |
| Shell/package identity | Every run | Exact candidate SHA; both manifest IDs; `pretty.omagen.bar.active == true`; Omagen layers present; fallback absent | `BLOCKED`; no desktop flows |
| Keyboard and pointer | Every run | Each route changes private control state, then expected Omagen state; pointer click fixture passes | `BLOCKED` dependent flows; report environment vs target evidence |
| Portal image return | Every image-dependent run | Real Omagen chooser returns portal URI and loads owned fixture | FUSE failure blocks native chooser flows; VM/runner with FUSE needed; simulation is fallback evidence only |
| Current runtime | Omarchy 4.6 / Hyprland 0.57+ | Startup, selected bar identity, overlay and relevant flow assertions | Record failure/incomplete with artifacts |
| Legacy runtime | Separately provisioned Hyprland <0.57 | Startup and supported legacy behavior | `INCOMPLETE` if image unavailable; no inference from 0.57.2 |
| Lifecycle | Every readiness-qualified run | Setup; Preview/visible restoration; disposable Apply; Demo cleanup; interrupted recovery; install/upgrade/uninstall/rollback | Per-case status, evidence, cleanup; overall not pass if required case unresolved |
| Local repository | Candidate checkout | Focused runner/fixture tests, relevant Qt/QML tests, package gate | Separate local gate result from live desktop status |

## Risks and Manual Validation

- Private D-Bus/portal integration and FUSE availability depend on the runner image. A VM/runner with working FUSE is the required native route if current runner limitations persist.
- `agent-desktop` and `shell listPlugins` IPC details must be confirmed against the private shell version before implementing the runner; if shell IPC output is not available, stop and revise the evidence method before claiming identity.
- `NoNewPrivs` may prevent a helper from elevating. Record it and select compatible, scoped tools; never silently lower the setting.
- A private control pass does not prove Omagen UI focus; both targets are required.
- Old Hyprland coverage needs its own image. No availability is known from the previous rehearsal.
- Interactive validation still requires private Omarchy/Hyprland sessions; package tests cannot substitute for compositor, portal, pointer, or restoration behavior.

## Complexity Tracking

No constitution exception or new long-lived test framework is proposed. A single orchestration entry point, explicit report schema, and a separate older runtime image are justified by the existing failures spanning private session setup, input, portal readiness, cleanup, and version coverage.
