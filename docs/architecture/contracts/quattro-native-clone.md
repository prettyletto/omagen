# Native Quattro clone contract

`NativeBarClone.qml` is checked-in vendor compatibility code. It is a
maintained copy/fork of Omarchy Quattro's native Bar implementation used when
the Omagen full-Bar host must reproduce the native workspace presentation.

The file is intentionally kept at the repository root because Quickshell
module loading and the installed Bar preset currently depend on that path.
It is not part of the normal Omagen Bar host refactor surface.

## Maintenance record

- Upstream source: the installed Omarchy Quattro native `Bar.qml` and its
  workspace presentation dependency.
- Upstream commit: not recorded in the current dev checkout; record the
  exact Omarchy/Quattro revision before the next synchronization.
- Import date: legacy code retained for current full-Bar compatibility.
- Local modifications: URL-loaded workspace presentation, the minimum
  compatibility adjustments required by Omagen's full-Bar entry point, and
  the local monitor-move guard described below. This is not a complete
  synchronization of the clone with current upstream source.

### Omarchy 4.6 monitor-move compatibility

Omarchy PR [#17229](https://github.com/omacom/omarchy/pull/17229), merged as
`796e169ab4deb64016ae73069c7d558b6007d710`, removed
`qs.Ui.ScreenMoveRemap` after Hyprland 0.57 began following monitor moves
without forced layer-surface remapping. Omagen removes the host-type reference
from this clone and uses `bar/MonitorMoveGuard.qml` only when the bar root's
single startup probe validly detects Hyprland below 0.57. On Hyprland 0.57 and
newer, the guard stays disabled. A failed or invalid probe also leaves it
disabled and logs a warning; because the probe runs once, retry requires a
shell restart.

## Update procedure

1. Compare the installed Quattro source with `NativeBarClone.qml` and
   `WorkspacePresentation.qml`.
2. Record the upstream revision and every local modification in this document.
3. Validate the `native` Bar preset on horizontal and vertical monitors.
4. Run the Bar-focused tests and the full QML/package gate.

Agents should not edit or decompose the clone unless the task explicitly
concerns upstream Quattro compatibility. Normal Bar preset and host work
belongs in `bar/` and `OmagenBar.qml`.
