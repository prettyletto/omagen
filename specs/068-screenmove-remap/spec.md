# Feature Specification: Omarchy 4.6 Full Bar Startup Compatibility

**Feature Branch**: `codex/issue-68-screenmove-remap`

**Created**: 2026-12-04

**Status**: Approved for implementation under the maintainer's delegated Spec Kit authorization

**Input**: User report: Omagen's full bar fails to load after upgrading to Omarchy 4.6, reporting `ScreenMoveRemap is not a type` and falling back to Omarchy's built-in bar.

## Context

Omarchy 4.6 removed the shell component that Omagen's full-bar surfaces still reference. Upstream reports that Hyprland 0.57 now moves layer surfaces with their monitor, making the old remap workaround unnecessary. The previous Hyprland version used that workaround when a monitor's origin changed. Omagen must remove its dependency on the host component while preserving the older behavior on Hyprland versions that still need it.

## User Scenarios & Testing

### User Story 1 - Start the Omagen full bar after upgrading (Priority: P1)

An Omarchy user who has enabled `pretty.omagen.bar` upgrades to Omarchy 4.6 and expects their selected Omagen bar to start with the shell.

**Why this priority**: The full bar currently fails to load, preventing users from using the product.

**Independent Test**: In a private Omarchy 4.6 desktop session, enable the Omagen full bar, start or restart the private shell, and confirm the selected Omagen bar appears with no unresolved-type error or fallback to the built-in bar.

**Acceptance Scenarios**:

1. **Given** Omarchy 4.6 with Hyprland 0.57 and `pretty.omagen.bar` enabled, **When** the shell loads the plugin, **Then** the selected Omagen bar loads without a missing-type error and the built-in fallback is not selected.
2. **Given** Hyprland 0.57 or newer and a monitor arrangement change, **When** the compositor moves the monitor, **Then** the Omagen bar follows without a forced unmap/remap cycle.
3. **Given** a supported Hyprland version before 0.57 is validly detected and a monitor arrangement change, **When** the monitor origin changes, **Then** the existing remap workaround remains active.
4. **Given** the full bar uses its native-clone path, **When** bar surfaces are created, **Then** the native-clone path remains the only visible bar surface and Omagen's hidden and auto-hide behavior still works.
5. **Given** private Omarchy 4.6 validation and all automated gates pass, **When** the documented local development installer is applied and the shell is restarted, **Then** the maintainer's current session loads the verified fix. The current session is deployment-only and is not used for testing.

### Edge Cases

- Both the replacement surface and the native-clone surface must load without the removed host component.
- If the compositor version command fails, its output is truncated, or its JSON cannot be parsed, the bar MUST still start, the legacy remap guard MUST remain disabled, and a warning MUST be logged. Because the version probe runs once at startup, a pre-0.57 system needs a shell restart before the legacy workaround can be enabled.
- Selecting the native-clone path must continue to suppress the replacement surface.
- Hiding or auto-hiding the bar must continue to park its surface and release the exclusive zone as before.

## Requirements

### Functional Requirements

- **FR-001**: The full bar MUST load on Omarchy 4.6 without relying on shell components removed from that release.
- **FR-002**: The full bar MUST preserve the existing native-clone selection, replacement-surface selection, and hide/auto-hide behavior.
- **FR-003**: When a complete probe output validly detects the running Hyprland version, the full bar MUST keep monitor-remap behavior before 0.57 and MUST disable forced remapping on 0.57 and newer. When version detection fails, output is truncated, or the version is unknown, it MUST leave forced remapping disabled and log a warning.
- **FR-004**: Automated repository checks MUST detect a reintroduction of the removed host-component dependency in full-bar QML.
- **FR-005**: The compatibility policy MUST have behavioral tests for supported pre-0.57 and 0.57+ version outputs, failed commands, truncated output, and invalid or unknown version data, including warning results.
- **FR-006**: After private 4.6 validation and automated gates pass, the verified issue branch MUST be applied to the maintainer's current session using the documented local development installer and shell restart.
- **FR-007**: The native-clone contract and private desktop testing guidance MUST record the upstream removal, Omagen's compatibility policy, and the required 4.6 and pre-0.57 checks.

## Success Criteria

### Measurable Outcomes

- **SC-001**: A private Omarchy 4.6 startup check reports zero `ScreenMoveRemap is not a type` errors and confirms Omagen's selected bar is active instead of the built-in fallback.
- **SC-002**: The compatibility policy enables legacy remapping for a valid Hyprland 0.56 JSON version, disables it for 0.57 and newer, and disables it for malformed or unavailable version output.
- **SC-003**: The private 4.6 monitor-move check confirms the bar follows without a forced unmap/remap; the older supported environment retains its existing remap behavior when available.
- **SC-004**: Qt 6 QML behavior tests, QML lint, and the full repository package gate pass.
- **SC-005**: The documented local development installer applies the verified issue branch to the maintainer's current session and the shell restart completes after private validation.
- **SC-006**: The native-clone contract names Omarchy PR #17229 and Omagen's local guard; the private testing guide and testing skill describe both supported-version checks.

## Assumptions

- Omarchy 4.6 uses Hyprland 0.57, whose layer surfaces follow monitor movement without the old remap workaround.
- The repository's release checklist requires testing both supported Omarchy versions, so the pre-0.57 workaround remains available for older supported systems.
- The change is limited to the removed-component startup failure and monitor-move compatibility. Other Omarchy 4.6 API removals are out of scope.
- Interactive validation runs only in a private desktop session; a later local installation into the maintainer's current session is deployment, not a test environment.
