# Private desktop runner handoff

## Scope

Issue #72 adds deterministic private release-run evidence for the full bar,
Omagen setup overlay, and input readiness. The approved specification is the
source of scope. This change updates runner tooling, evidence tests, and the
testing guide; it does not change Omagen product QML or the maintainer's live
desktop.

## Validation

- Seven focused private input tests pass, including movement-versus-click,
  exact fixture-browser cleanup, and Omagen prompt-to-Setup layer transition.
- `python3 -m py_compile`, `zsh -n`, and `git diff --check` pass.
- `PATH=/usr/lib/qt6/bin:$PATH GOCACHE=/tmp/omagen-gocache ./scripts/v1-check.sh`
  passes, including Go normal/race tests, vet, bundled-backend provenance,
  CLI smoke tests, package checks, and Omarchy 4.6 bar startup compatibility.
  QML lint emits existing unresolved Omarchy import/type warnings; the gate
  accepts them and completes successfully.
- Local merged candidate `330f6cdcedcdc7c934c898ea489a35e1ab90f308` was run
  through `/tmp/omagen-72-full-private-run-20261206-final3/report.json`.
  Private Omarchy 4.6 / Hyprland 0.57.2 verified the active Omagen full bar,
  exact keyboard marker, control click count change, Omagen native-mode button
  transition into Setup, and Escape closure. The control Chromium process was
  stopped by its verified PID. Exact private session
  `session-1796573110-450048` stopped successfully and preserved its artifacts.

## Remaining evidence and implementation

The full release report is correctly `INCOMPLETE`. The private document portal
FUSE mount fails with `Operation not permitted` while the session records
`NoNewPrivs=1`; the actual chooser URI round-trip therefore remains blocked.
The six lifecycle scenarios are still not executed by the runner, and the
pre-0.57 matrix cell needs a separate provisioned private runtime. Do not mark
the issue or release rehearsal complete until those checks are implemented
and pass, or their approved alternative is recorded.
