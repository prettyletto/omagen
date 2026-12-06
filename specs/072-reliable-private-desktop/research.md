# Research: Reproducible Private Desktop Release Runs

## Evidence and current baseline

- Issue #72 exists and targets the reproducibility gaps left by issue #70's v2.0.4 release rehearsal.
- Repository UI-testing guidance requires a private `agent-desktop` session with its own compositor, HOME, XDG directories, Wayland runtime, and process group. It prohibits host desktop fallback and requires exact-session input, inspection, and stop operations.
- The recorded 2026-12-04 rehearsal used Omarchy tag `v4.6.0` and Hyprland `0.57.2`. The staged bar and overlay appeared, but setup selection did not respond to keyboard input. A pointer prototype moved the cursor but failed its isolated click fixture. The private document portal reported FUSE mount failure. Image chooser, Preview, Apply, Demo, recovery, and restore were not validated.
- The 0.57.2 environment cannot verify the pre-0.57 compatibility cell. The older runtime needs a separately provisioned private image/VM.
- Omarchy `shell listPlugins` reports plugin `active` state. For bar plugin `pretty.omagen.bar`, this is required identity evidence; `omarchy-bar` layer namespace is not sufficient. Corroborate with private layer inspection and ensure the native fallback is inactive.
- Native portal proof requires a real chooser interaction and a document URI returned into Omagen that loads the repository fixture. A synthetic URI, direct path injection, or mocked chooser is a distinct fallback check only.
- Record the private runner's `NoNewPrivs` state because it can constrain commands that attempt privilege escalation; don't treat it as a product failure or silently disable it.

## Decisions

1. Define one repeatable entry point as the owner of run creation, exact candidate staging, readiness, matrix execution, artifact collection, and unconditional run-scoped cleanup.
2. Use readiness gates before release flows: validate isolation and shell/plugin identity; prove keyboard/pointer on a control and on Omagen; prove actual portal URI round-trip. Report blocked prerequisites before dependent flows.
3. Keep evidence native-vs-fallback and control-vs-Omagen separate. Require a passing click fixture before allowing the pointer route to operate release-flow controls.
4. Use a separately provisioned VM/runner with working FUSE when the current private runner cannot mount the document portal. Do not claim native portal coverage from simulation.
5. Record per-case status, exact candidate and runtime versions, logs/screenshots, and cleanup; preserve artifacts on failure while cleaning only the run's private resources.
6. Run Omarchy 4.6 / Hyprland 0.57+ and pre-0.57 as independent matrix cells. A missing older runtime is explicitly incomplete, not inferred from QML policy tests.
7. Keep Omagen product defects and runner/environment fixes distinguishable. The harness issue may repair reusable test infrastructure and docs; newly discovered product behavior changes require separate issue/spec approval.

## Scope boundary

This package plans reproducible private release testing and its evidence path. It does not authorize a live desktop operation, change host services/configuration, promote a release, alter package behavior unrelated to a confirmed testability defect, or treat simulated input/portal routes as real desktop evidence.
