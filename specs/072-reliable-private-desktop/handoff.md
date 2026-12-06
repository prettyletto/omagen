# Private desktop runner handoff

## Scope

Issue #72 adds a private test runner for the bar, overlay, and release
workflows. The maintainer approved the specification on 2026-12-06.
Product packages, Go and QML behavior, and user desktop configuration were
preserved.

## Validation

- Nine focused Python tests, zsh syntax, and the staged whitespace check
  passed. The full local package gate passed with
  `PATH=/usr/lib/qt6/bin:$PATH GOCACHE=/tmp/omagen-gocache ./scripts/v1-check.sh`.
  The older default Qt lint executable failed on an existing test file.
- Local release projection and merge provenance passed from exact dev
  `fd18440a5e98fa87db0717946ec05decab23aa7f` and main
  `1850265247a8b522332dbf907c09e983402cb0b0`. The runner used the
  disposable merged commit `330f6cdcedcdc7c934c898ea489a35e1ab90f308`.
- Private Omarchy 4.6 / Hyprland 0.57.2 reported the correct active bar
  and inactive native fallback. Foot received the exact keyboard marker.
  The actual Omagen setup layer appeared on summon and disappeared after
  private Escape. The exact session stopped and preserved its evidence
  under `/tmp/omagen-72-overlay-check-3/`.

## Remaining evidence and implementation

The report and default command remain incomplete. No pointer injector has a
passing click fixture. The mount failed with `Operation not permitted` and
the runner recorded `NoNewPrivs=1`. The native chooser URI was not observed.
A FUSE-capable private runtime and a separate pre-0.57 runtime are needed
for the remaining integration checks. The lifecycle case list is reported,
but automated execution and per-case timeouts of those flows are still open.
Keep #72 open until those requirements are implemented and verified.
