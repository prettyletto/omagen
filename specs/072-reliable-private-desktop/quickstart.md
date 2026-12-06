# Quickstart: Private Desktop Release Run

Use the runner for the implemented private startup and keyboard probes. The remaining release cases are recorded in the result and are still pending.

## Prerequisites

- An isolated `agent-desktop` runtime with its own compositor, HOME, XDG directories, Wayland runtime, private D-Bus, and process group.
- Real Omarchy shell, Hyprland, and Quickshell staged in the private runtime.
- A separate pre-0.57 private VM/runner for the legacy matrix cell; the available 0.57.2 runtime cannot cover it.
- A private document portal with working FUSE for native chooser evidence. If unavailable, use an isolated VM/runner with FUSE; simulated selection is fallback evidence only.
- Exact candidate SHA and repository-owned fixtures. No user configuration or files.

## Run sequence

1. From the exact candidate checkout, run `scripts/private-desktop-release-run.zsh --candidate <full-sha>`. Pass `--source-repo <checkout>` if the full merge commit is stored in a different disposable clone.
2. Review the preflight report. Continue only when private isolation, versions, stock config, separate manifests, fixture inventory, and active plugin identity are verified. Require private `shell listPlugins` to report `pretty.omagen.bar.active == true`, verify Omagen layers, and ensure the native bar fallback is not active.
3. Prove keyboard and pointer fixture effects on a private control, then on Omagen. A moving cursor is not a passing click. Confirm focus and focusability for keyboard diagnosis.
4. Prove image selection through Omagen's real portal chooser and verify the portal URI is returned and loaded. If FUSE/portal readiness fails, stop dependent flows and choose the isolated FUSE-capable runner; record any simulation as fallback.
5. Execute readiness-qualified setup, Preview/visible restoration, disposable Apply, Demo cleanup, interrupted recovery, and install/upgrade/uninstall/rollback cases. Use only the run's disposable private destination.
6. Review per-case statuses, metadata, logs/screenshots, cleanup outcomes, and `NoNewPrivs`. Stop the exact session on every exit.
7. Run repository-local focused tests and `GOCACHE=/tmp/omagen-gocache ./scripts/v1-check.sh`; report those under a separate local-check heading.

## Result interpretation

Allowed case statuses are `PASS`, `FAIL`, `BLOCKED`, `NOT_RUN`, and `INCOMPLETE`. Failed prerequisite-dependent cases are `BLOCKED`. Missing matrix/runtime capability or missing evidence is `INCOMPLETE`. Overall desktop evidence is `PASS` only if all required readiness gates and matrix cases pass. Local package gates do not turn an incomplete live check into a pass.
