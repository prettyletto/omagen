# Task handoff

## Bounded context

Bar compatibility for `pretty.omagen.bar` on the Omarchy 4.6 / Hyprland 0.57 transition.

## Read route

- Recipe: `docs/agents/recipes/bar-change.md`
- Canonical contract: `docs/architecture/contracts/quattro-native-clone.md`
- Source: `OmagenBar.qml`, `BarSurface.qml`, `NativeBarClone.qml`, `bar/MonitorMoveGuard.qml`, and `bar/MonitorMovePolicy.js`

## Change summary

- Removed the dependency on Omarchy's deleted `ScreenMoveRemap` QML type.
- Added an Omagen-owned monitor-move guard enabled only for a valid Hyprland version below 0.57. Failed, truncated, malformed, and unknown probes leave the guard disabled and log a warning.
- Added version-policy behavior tests, a source-contract regression check, package-gate integration, and private desktop test guidance.

## Preserved contracts/invariants

- The `pretty.omagen` overlay and `pretty.omagen.bar` full-bar manifests remain separate.
- The native-clone bar selection, replacement-surface selection, visibility, auto-hide, and exclusive-zone behavior remain intact.
- No backend command or JSON wire contract changed.

## Validation

- Automated: the focused QML compatibility suite passed 10/10; the full QML behavior suite passed 80/80; the focused source-contract check, focused `qmllint` for the new guard, `git diff --check`, and `scripts/v1-check.sh` passed. The source-contract check was confirmed failing against the old QML references before the implementation.
- Private desktop: used a private `agent-desktop` session with the temporary upstream Omarchy checkout at tag `v4.6.0` (commit `1b37ae97a9c2f52ed8ad156182f6b6505175d10e`), Quickshell 0.3.2, and Hyprland 0.57.2. The private `shell.json` selected `pretty.omagen.bar`; the shell loaded the bar on both private monitors, with no `ScreenMoveRemap` message and no QML configuration errors. After reloading the private compositor with `HEADLESS-1` moved from x=0 to x=500, the `omarchy-bar` layer moved to x=500 and retained its layer address and Quickshell process. This confirms the 0.57+ path does not force an unmap/remap. Captured evidence: `/home/prettyletto/.local/state/agent-desktop/sessions/session-1796432537-213659/app-1796432606.log` and `/home/prettyletto/.local/state/agent-desktop/captures/session-1796432537-213659-20261204-220459.png`.
- The Omarchy checkout's embedded `version` marker reads `4.0.0.alpha`; the exact upstream `v4.6.0` Git tag and full commit above identify the tested shell source.
- Private-only limitation: no pre-0.57 compositor image was available. The Hyprland 0.56 policy and legacy pulse are covered by the QML behavior tests; a live pre-0.57 monitor-move check remains unverified.
- Requested live deployment: `./dev-install.sh --skip-build` exited 0, installed the current worktree's overlay and full-bar packages under `~/.config/omarchy/plugins/`, rescanned plugins, enabled `pretty.omagen`, and completed the shell restart. The live desktop was not used as a test environment.

## Follow-up debt

- Repeat the private monitor-move smoke on a pre-0.57 Hyprland environment when one is available.
