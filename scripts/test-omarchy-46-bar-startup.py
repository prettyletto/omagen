#!/usr/bin/env python3
"""Guard the Omarchy 4.6 full-bar startup and monitor-move contract."""

from pathlib import Path
import re
import sys


ROOT = Path(__file__).resolve().parents[1]


def require(condition: bool, message: str) -> None:
    if not condition:
        raise AssertionError(message)


def main() -> int:
    omagen_bar = (ROOT / "OmagenBar.qml").read_text(encoding="utf-8")
    bar_surface = (ROOT / "BarSurface.qml").read_text(encoding="utf-8")
    native_clone = (ROOT / "NativeBarClone.qml").read_text(encoding="utf-8")
    gate = (ROOT / "scripts/v1-check.sh").read_text(encoding="utf-8")

    for name, source in (
        ("BarSurface.qml", bar_surface),
        ("NativeBarClone.qml", native_clone),
    ):
        require("ScreenMoveRemap" not in source,
                f"{name} still references the removed Omarchy ScreenMoveRemap type")
        require("remapGuard.remapping" not in source,
                f"{name} still uses the removed host remap guard binding")
        require("Bar.MonitorMoveGuard" in source,
                f"{name} does not use Omagen's local monitor-move guard")

    require("!(bar && bar.nativeDefaultClone === true)" in bar_surface,
            "BarSurface.qml must remain suppressed when the native clone is selected")
    require("visible: !monitorMoveGuard.remapping && !(bar && bar.nativeDefaultClone === true)" in bar_surface,
            "BarSurface.qml visibility must remain gated by the local guard and native-clone selection")
    require("visible: !monitorMoveGuard.remapping" in native_clone,
            "NativeBarClone.qml visibility must remain gated by the local monitor-move guard")
    require("panel.surfaceHidden ? ExclusionMode.Ignore : ExclusionMode.Auto" in bar_surface,
            "BarSurface.qml must preserve hidden-surface exclusive-zone behavior")
    require("root.barHidden ? ExclusionMode.Ignore : ExclusionMode.Auto" in native_clone,
            "NativeBarClone.qml must preserve hidden-surface exclusive-zone behavior")
    require("active: panel.bar ? panel.bar.legacyMonitorRemapEnabled === true : false" in bar_surface,
            "BarSurface.qml must only enable the local guard from the detected legacy policy")
    require("active: root.legacyMonitorRemapEnabled" in native_clone,
            "NativeBarClone.qml must only enable the local guard from the detected legacy policy")

    require(re.search(r'command\s*:\s*\[\s*"hyprctl"\s*,\s*"version"\s*,\s*"-j"\s*\]', omagen_bar) is not None,
            "OmagenBar.qml must run one JSON Hyprland version probe")
    require(len(re.findall(r'"hyprctl"\s*,\s*"version"\s*,\s*"-j"', omagen_bar)) == 1,
            "OmagenBar.qml must run exactly one Hyprland version probe")
    require("MonitorMovePolicy.evaluateProbe" in omagen_bar,
            "OmagenBar.qml must pass process status and bounded output through the tested policy")
    require("if (result.warning !== \"\")" in omagen_bar and "console.warn" in omagen_bar,
            "OmagenBar.qml must log version-probe warnings without preventing bar startup")
    require("test-omarchy-46-bar-startup.py" in gate,
            "scripts/v1-check.sh must run this regression check")

    print("Omarchy 4.6 full-bar startup contract: PASS")
    return 0


if __name__ == "__main__":
    try:
        raise SystemExit(main())
    except AssertionError as error:
        print(f"FAIL: {error}", file=sys.stderr)
        raise SystemExit(1)
