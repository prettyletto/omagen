---
name: testing-omagen
description: Run Omagen interactive and release checks in an isolated private desktop.
---

# Testing Omagen

Use a private `agent-desktop` session for interactive testing. The session must
have its own compositor, HOME, XDG directories, and process group. Never target
the user's live Hyprland instance, shell, installed plugins, or user data. Use
the private desktop tools when available; otherwise use the `agent-desktop` CLI
with the exact session ID returned by `start` on every operation.

Read [the private testing guide](../../docs/development/ui-testing.md) for
staging, the release merge simulation, and known limitations. This skill does
not replace Go, QML behavior, package, or provenance checks.

For a private release evidence run, use
`scripts/private-desktop-release-run.zsh --candidate <full-40-character-sha>`.
Review its `report.json`; staging success does not imply active plugin identity
or input/portal readiness. Run a dependent scenario only after its native
readiness checks pass. Treat unavailable click/portal capabilities and the
pre-0.57 runtime as blocked or incomplete, and preserve the generated evidence.
The entry point exits 3 when required evidence is incomplete or blocked. Use
`--source-repo <local-checkout>` for exact candidate SHAs held in another
disposable checkout.

For full-bar compatibility changes, follow the guide's monitor-move section:
use private Omarchy 4.6 / Hyprland 0.57 to verify startup and no forced
unmapping, then a private pre-0.57 session when available to verify the
legacy remap pulse. Record an unavailable older runtime as an incomplete live
check; do not substitute the maintainer's active desktop.

## Guardrails

- Run the runtime's doctor and inspect the private session before acting. Stage
  the overlay and full bar as separate plugin products under the private HOME.
  Disable host-facing services and use a private D-Bus session.
- Use only scoped input and inspection for the exact private session. Do not
  use global `ydotool`, the live `scripts/ui-test` helper, broad process kills,
  or a host desktop fallback. The release runner automatically verifies a
  private browser click, recording the target geometry and before/after
  screenshots. Its helper waits for the seat capability, primes pointer motion
  after re-entry, then checks the visible count and page title. Protocol
  delivery alone is not a click pass. Pointer clicks require a reviewed virtual-pointer
  implementation and a passing isolated click fixture. For the control,
  `scripts/private-desktop/virtual-pointer-probe.zsh` connects only to explicit
  private runtime/socket arguments; require the visible click count and page
  title to advance in `fixtures/private-desktop/click-control.html`. Protocol
  motion or a `SENT` helper result alone is not a click pass. The runner closes
  the private control browser by its verified PID, then requires the Omagen
  runtime prompt to close into Setup after a pointer click and the Setup layer
  to close after Escape. These setup checks do not prove chooser or lifecycle
  interactions.
- Use repository-owned image fixtures. Do not inspect the user's Pictures or
  copy user desktop settings into the private home.
- Treat Apply as a permanent operation within the fixture; run it only in an
  isolated environment with an explicit disposable destination. Preview tests
  must exercise the UI's Restore & close or Cancel path and verify restoration.
- Stop the exact session on success or failure. If session isolation, keyboard
  focus, pointer support, portal selection, or cleanup is uncertain, stop and
  record the check as incomplete instead of reporting an end-to-end pass.
- Record `NoNewPrivs` and never disable it as a workaround. If portal FUSE is
  unavailable, use a separate isolated VM/runner with working FUSE; a direct
  fixture URI or mocked chooser is fallback evidence only.
- When an Omagen change affects a tested flow, update the affected tests,
  fixtures, automation, and guide as part of that change, or record the gap.
