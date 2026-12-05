# Research: Omarchy 4.6 Full Bar Startup Compatibility

## Findings

- Omarchy PR #17229 removed `shell/Ui/ScreenMoveRemap.qml`, its `qs.Ui` registration, and its uses in the native Bar, Dock, and Background. The PR explains that Hyprland 0.57 moves layer surfaces with their monitors, so the old hide/show remap workaround is no longer needed and caused a visible blink.
- Omarchy discussion #21041 documents the same 4.6 compatibility failure in cloned bars: `ScreenMoveRemap is not a type`. Its suggested fix is to remove the host component and the `remapping` visibility guard.
- The Omagen full bar has exactly two affected surface implementations: the replacement surface in `BarSurface.qml` and the native clone surface in `NativeBarClone.qml`.
- The removed helper was a workaround for older Hyprland versions when a monitor origin changed. The repository's release process requires both supported Omarchy versions to be tested, so the behavior must remain available when a valid version below Hyprland 0.57 is detected.
- The official Hyprland `hyprctl` guide documents `hyprctl version -j` as the command that reports the running compositor version as JSON. Omagen already uses `Quickshell.Io.Process` in its bar root, so the compatibility decision can be made once at startup without adding a package dependency.
- Upstream Hyprland version JSON exposes a semantic `version` value and a `tag`; the parser uses `version` first and `tag` as a fallback for older build output. Unknown tags are treated as unknown rather than guessed.
- `BarSurface.qml` separately suppresses the replacement panel while the native clone is selected. `NativeBarClone.qml` separately controls its exclusive zone and parking through `barHidden`; these are Omagen-owned behavior and must remain intact.

## Decisions

- **Decision**: Remove all references to the host `ScreenMoveRemap` type. Add a small Omagen-owned monitor-move guard and gate it by the running Hyprland version.
- **Rationale**: This prevents type resolution failure on Omarchy 4.6 while preserving the workaround for older supported versions.
- **Alternatives considered**:
  - Delete all remapping behavior: rejected because the previous supported compositor used the workaround and the repository requires testing both supported versions.
  - Vendor the workaround unconditionally: rejected because it reinstates the forced blink that Omarchy removed for Hyprland 0.57.
  - Detect the Omarchy release number: rejected because the compositor capability is the relevant boundary and Omarchy's update can temporarily leave an older compositor running.
- **Decision**: Read the running compositor's version once in the Omagen bar root and pass the resulting policy to both full-bar surface paths.
- **Rationale**: Both surfaces then make the same compatibility choice without spawning a process for every monitor window.
- **Decision**: Keep the local guard disabled until a valid version response proves the compositor is older than 0.57; leave it disabled and log a warning if the command fails or its response cannot be parsed.
- **Rationale**: Hyprland 0.57+ must never receive the old forced remap pulse. An unknown version should not prevent bar startup or introduce a blink; the policy failure remains visible in logs. The supported pre-0.57 path is enabled only on positive version evidence.
- **Trade-off**: If the single startup probe cannot report a valid version on a pre-0.57 host, the old monitor remap workaround will remain inactive until the shell restarts and the probe succeeds. This is preferred to causing a remap blink on Omarchy 4.6.
- **Decision**: Cover version parsing with QML behavior tests, add a source-contract check to the full package gate, and record the vendor-clone delta.

## Sources

- Omarchy PR #17229: https://github.com/omacom/omarchy/pull/17229
- Omarchy discussion #21041: https://github.com/omacom/omarchy/discussions/21041
- Hyprland `hyprctl` guide: https://wiki.hypr.land/configuring/core/advanced-configuration/using-hyprctl/
- Hyprland version JSON example: https://github.com/hyprwm/Hyprland/discussions/13690
