# Feature Specification: Reproducible Private Desktop Release Runs

**Feature Branch**: `codex/issue-72-reliable-private-desktop`

**Created**: 2026-12-05

**Status**: Draft — ready for maintainer review; implementation approval pending

**Input**: GitHub issue #72, “Make Omagen private desktop release runs reproducible,” and maintainer direction to use a real private desktop counterpart, stock private configuration, synthetic fixtures, explicit readiness gates, and per-case cleanup.

## User Scenarios & Testing

### User Story 1 - Launch a reproducible private release desktop (Priority: P1)

A maintainer launches a private desktop from one documented entry point using an exact Omagen candidate with real packaged Omarchy, Hyprland, and Quickshell. The run gets isolated HOME, XDG directories, Wayland runtime, D-Bus and process group; stock Omarchy configuration; separate `pretty.omagen` and `pretty.omagen.bar` packages; and repository-owned synthetic image fixtures.

**Why this priority**: Every interactive release check depends on a repeatable and isolated desktop whose candidate and active plugin can be identified.

**Independent Test**: Start and stop one private run. Verify recorded candidate and host versions, isolation paths, stock config provenance, separate manifests, fixture inventory, and successful cleanup. Inspect Omarchy's private `shell listPlugins` result and require `pretty.omagen.bar.active == true`; corroborate with private layers and no native fallback. The shared `omarchy-bar` layer namespace alone does not prove plugin identity.

**Acceptance Scenarios**:

1. **Given** supported prerequisites and a selected full candidate SHA, **When** the entry point starts a run, **Then** it records the exact candidate, Omarchy/Hyprland/Quickshell versions, private isolation identifiers, stock config source, fixture IDs, both manifest identities, and per-session process group.
2. **Given** both bar and overlay packages are staged, **When** the private shell reports loaded plugins, **Then** the run verifies `pretty.omagen.bar.active == true`, checks expected Omagen layers, and confirms the native fallback is not active.
3. **Given** any setup or scenario failure, **When** the run exits, **Then** its cleanup path stops only the exact private session/process group and removes only run-owned temporary files, while preserving logs, screenshots, and a final cleanup result.

### User Story 2 - Prove native input and image selection before release flows (Priority: P1)

A maintainer establishes that private keyboard and real pointer input work on a private control and on Omagen itself, and that the actual document portal returns a repository fixture URI into the private application. Readiness failures are reported before dependent flows begin.

**Why this priority**: The previous rehearsal's input and image chooser failures made setup, Preview, Apply, Demo, and recovery evidence unreliable.

**Independent Test**: Run separate private control and Omagen input fixtures; require a positive target-state change for each. Invoke Omagen's real chooser via the private portal and verify the selected repository fixture URI is returned to Omagen and loaded. Mark each mechanism independently as native or fallback; simulated input or portal fixtures never count as native integration evidence.

**Acceptance Scenarios**:

1. **Given** a fresh private session, **When** keyboard and pointer fixtures are run on a private control, **Then** each fixture proves the intended key/click effect and its session-scoped delivery path.
2. **Given** control fixtures pass, **When** the same input paths operate Omagen setup, **Then** the intended selection and resulting setup state change are visible and recorded; pointer support is not accepted until a click fixture passes.
3. **Given** portal readiness is available, **When** a repository-owned image is selected through the real portal, **Then** the actual URI returned to the private Omagen process is recorded and the image loads.
4. **Given** portal FUSE is unavailable, **When** readiness is assessed, **Then** native portal-dependent cases are marked blocked before launch; the run reports prerequisites and an isolated VM/runner with working FUSE as the supported alternative. A simulated URI or file chooser is recorded only as a separate fallback result.
5. **Given** any required input fixture fails, **When** release flows are considered, **Then** dependent flows do not start and the report identifies the exact environment issue or repository defect requiring follow-up.

### User Story 3 - Execute and report the private release matrix (Priority: P2)

A maintainer runs a versioned set of desktop lifecycle cases and receives a case-by-case report with artifacts, statuses, and cleanup results.

**Why this priority**: Release decisions need evidence for supported real desktop behavior, including install lifecycle and older runtime compatibility.

**Independent Test**: On the supported Omarchy 4.6 / Hyprland 0.57+ runtime, execute all readiness-qualified scenarios in a disposable private home. Where a pre-0.57 runtime is required, use a separately provisioned matrix image; the current 0.57.2 host does not satisfy that cell. Require saved screenshots/logs and cleanup evidence for every started case.

**Acceptance Scenarios**:

1. **Given** input and portal readiness pass, **When** setup, Preview with visible restoration, disposable Apply, Demo cleanup, interrupted recovery, and install/upgrade/uninstall/rollback are run, **Then** each case has a separate result, expected-state assertion, exact candidate/runtime metadata, logs/screenshots, and cleanup result.
2. **Given** one flow fails, **When** remaining cases are independent and safe, **Then** each receives an explicit status without hiding or relabeling the failure; interrupted state is recovered only within the disposable private environment.
3. **Given** a supported pre-0.57 matrix image is unavailable, **When** release evidence is summarized, **Then** the legacy runtime cell is marked unavailable/incomplete and never inferred from 0.57.2 or from policy unit tests.
4. **Given** all relevant local checks are complete, **When** results are handed off, **Then** repository package gates and private interactive results are separate headings, with hosted checks or unavailable live cells identified accurately.

### Edge Cases

- The private shell starts but has no active Omagen plugin, or the native fallback is selected.
- `shell listPlugins` or structured output is unavailable; layer namespace alone cannot establish active plugin identity.
- Keyboard input works in a terminal but not in the Omagen target; focus or widget focusability may explain a failure independently from the injector.
- The pointer moves but the isolated click fixture does not pass.
- The portal daemon is present but document URI return or FUSE mounting fails.
- Candidate assets, plugin manifests, or runtime versions differ from the requested exact matrix.
- A scenario crashes or times out and still requires cleanup; logs and screenshots must remain available.
- `NoNewPrivs` is enabled in the session process. Record its value and document its impact on tools that attempt privilege escalation; do not silently disable it.
- Pre-0.57 image provisioning is unavailable although the 0.57.2 path passes.

## Requirements

### Functional Requirements

- **FR-001**: The project MUST provide one documented entry point for a private desktop release run that accepts an exact candidate and records all required session and runtime identity.
- **FR-002**: The run MUST isolate HOME, XDG directories, Wayland runtime, D-Bus, compositor, and process group, and MUST use stock private Omarchy configuration without importing user desktop configuration or files.
- **FR-003**: The run MUST stage `pretty.omagen` and `pretty.omagen.bar` from their separate manifests and use only repository-owned synthetic image fixtures.
- **FR-004**: The run MUST prove active full-bar identity using Omarchy `shell listPlugins` active state for `pretty.omagen.bar`, corroborated by private layer inspection and absence of the native fallback; layer namespace alone is insufficient.
- **FR-005**: Keyboard and pointer fixture checks MUST establish input delivery on a private control and on Omagen. A pointer path MUST remain unapproved until an isolated click fixture demonstrates a click effect.
- **FR-006**: Portal readiness MUST be tested through Omagen's actual chooser and document portal, and a native portal result MUST include the URI returned to Omagen and successful fixture loading.
- **FR-007**: The run MUST gate dependent flows on input and portal readiness and report an actionable prerequisite failure before starting those flows. If host FUSE is unavailable, documentation MUST identify a separate isolated VM/runner with working FUSE as the native-portal route and MUST keep simulated portal evidence distinct.
- **FR-008**: The supported desktop matrix MUST include Omarchy 4.6 with Hyprland 0.57+ and a separately provisioned pre-0.57 runtime case for legacy coverage; absence of the older image MUST be reported as incomplete.
- **FR-009**: Qualified sessions MUST cover setup, Preview and visible restoration, disposable Apply, Demo cleanup, interrupted recovery, and install/upgrade/uninstall/rollback. Each case MUST record expected outcome, status, candidate/runtime metadata, logs/screenshots, and cleanup result.
- **FR-010**: Session cleanup MUST execute after success, failure, timeout, or interruption, target only run-owned processes/resources, and preserve diagnostic artifacts while reporting cleanup outcome.
- **FR-011**: Testing guidance MUST record the session's `NoNewPrivs` state and explain the restrictions this imposes on privilege-escalating tools; tests MUST NOT silently change that host/session policy.
- **FR-012**: The run MUST distinguish repository package gates from private interactive evidence and MUST NOT claim a full release pass when any required matrix cell or readiness gate is incomplete.
- **FR-013**: Any confirmed Omagen product defect discovered by the harness MUST be recorded with reproduction evidence and separated into an issue/follow-up rather than silently broadening this harness change.

### Key Entities

- **Private Run**: One isolated desktop invocation, identified by candidate SHA, runtime versions, private paths, process group, and overall cleanup result.
- **Readiness Check**: A prerequisite check for input, active plugin identity, portal URI return, fixtures, and runtime availability, with native/fallback/blocked status.
- **Scenario Result**: One flow's expected state, actual outcome, status, captured artifacts, and cleanup evidence.
- **Runtime Matrix Cell**: An Omarchy/Hyprland/Quickshell combination with availability and completion status.

## Success Criteria

### Measurable Outcomes

- **SC-001**: One documented entry point creates and cleans an isolated session, and records all identity fields in FR-001 through FR-004 for every run.
- **SC-002**: Private control and Omagen keyboard and pointer fixtures produce independently observable expected changes; no pointer capability is reported as passing without a click fixture.
- **SC-003**: Native portal readiness is reported as passing only when the private Omagen chooser receives a repository fixture URI from the actual portal and loads it; FUSE-blocked environments report the alternative VM/runner before dependent flows.
- **SC-004**: Every readiness-qualified flow and install lifecycle case has a separate result and artifact record, with cleanup recorded after every case including failure paths.
- **SC-005**: The report identifies the 0.57+ and pre-0.57 runtime cells independently and marks unavailable cells incomplete.
- **SC-006**: Local package gates pass, or their exact failures are recorded separately from private desktop results; no overall release pass is reported with unverified required cases.

## Assumptions

- Issue #72 is a feature branch targeting `dev`; it provides reusable private testing infrastructure and evidence, not release approval or deployment.
- The last recorded private rehearsal (2026-12-04) used Omarchy 4.6.0 / Hyprland 0.57.2 and did not validate Omagen setup keyboard input, a passing pointer click, actual portal fixture return, Preview, Apply, Demo, recovery, or restoration. Its portal reported FUSE mount failure. These are gaps, not passes.
- A private control fixture may isolate session/input-tool faults from Omagen UI focus or accessibility behavior; these results must remain separately identified.
- When the current runner cannot provide FUSE, a separately provisioned isolated VM/runner with FUSE is an environment prerequisite for native portal evidence, not a reason to count a simulation as equivalent.
- `NoNewPrivs` is recorded and explained as an execution constraint. No test step changes the user's host configuration or disables the setting as a workaround.
- Installing/testing uses a disposable private home and synthetic fixtures only. No test reads user Pictures, user themes, active desktop settings, or host service state.
