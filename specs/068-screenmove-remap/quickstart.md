# Quickstart: Validate Omarchy 4.6 Bar Startup

## Automated checks

From the repository root in zsh:

```zsh
python3 scripts/test-omarchy-46-bar-startup.py
PATH=/usr/lib/qt6/bin:$PATH QT_QPA_PLATFORM=offscreen qmltestrunner -input qml/tests/tst_OmarchyMoveCompatibility.qml
PATH=/usr/lib/qt6/bin:$PATH qmllint OmagenBar.qml BarSurface.qml NativeBarClone.qml bar/MonitorMoveGuard.qml
PATH=/usr/lib/qt6/bin:$PATH GOCACHE=/tmp/omagen-gocache ./scripts/v1-check.sh
```

Expected result: the focused source-contract check, 0.56/0.57 and unknown-version policy behavior tests, QML lint, and the full package gate pass. Failed, malformed, or truncated version output leaves forced remapping disabled and yields a warning that the bar root logs. The source-contract check fails if either full-bar surface refers to the removed host component or loses its independent selection/visibility behavior.

## Private desktop checks

1. Follow `skills/testing-omagen/SKILL.md` and `docs/development/ui-testing.md` to start and inspect an isolated private session.
2. Stage `pretty.omagen.bar` separately under the private Omarchy plugin directory and select the Omagen full bar in the private shell configuration.
3. In private Omarchy 4.6 / Hyprland 0.57, start or restart the private shell. Review private logs and layers; confirm the Omagen bar appears without a `ScreenMoveRemap is not a type` error or built-in fallback.
4. On 0.57+, rearrange the private monitors when safely available and confirm the bar follows without forced unmapping. Confirm native-clone selection and hidden/auto-hide behavior.
5. On a private pre-0.57 session when available, rearrange monitors and confirm the compatibility guard retains the previous remap behavior.
6. Stop the exact private session and record the Omarchy and Hyprland versions, tested paths, and any unavailable checks.

Do not use the user's live shell, host `hyprctl`, or installed plugins for tests. After all private and automated checks pass, the verified worktree may be applied to the user's current session using the documented development installer, as specifically requested.
