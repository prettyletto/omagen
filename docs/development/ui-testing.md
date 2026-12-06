# Private desktop and release testing

Run interactive Omagen checks in a private `agent-desktop` session, never on the
user's active Hyprland/Omarchy desktop. Automated Go, QML, and package checks
remain required; the private desktop adds real compositor and shell coverage.
Use zsh for commands and retain the exact session ID returned by `start`.

## Private desktop setup

1. Run `agent-desktop doctor`, then `agent-desktop start`. Record its session ID,
   private HOME, runtime directory, compositor instance, and Wayland display.
   Prefer the `desktop_*` MCP tools when available. If the MCP environment lacks
   `XDG_RUNTIME_DIR`, the CLI may be run from the user's zsh environment; it
   must still create and target a private session.
2. Inspect that session's monitors, clients, and layers before launching apps:
   `agent-desktop inspect SESSION monitors`, `clients`, and `layers`. All later
   `launch`, `inspect`, `key`, `type`, `move`, `screenshot`, and `stop` calls
   must include that same session ID. Launch applications as argv arrays with
   `agent-desktop launch SESSION -- COMMAND ARGS...`.
3. Stage the exact checkout or release candidate under the session's private
   HOME. Omarchy reads `$HOME/.config/omarchy/shell.json` and
   `$HOME/.config/omarchy/plugins`, not just the XDG variables. Stage the
   `pretty.omagen` overlay/launcher and `pretty.omagen.bar` full bar separately
   with their respective manifests. Configure the private shell explicitly and
   disable host-facing services such as idle, lock, and night-light. Use a
   private D-Bus session; do not copy the user's configuration or themes.
4. Launch the Omarchy Quickshell host in the private session and summon the
   overlay through its private shell IPC. Check the private layers and capture
   screenshots before and after each interaction. The full bar may use the
   `omarchy-bar` namespace for its native-style clone; distinguish the baseline
   bar from temporary preview layers by inspecting the staged configuration.
5. Use the runtime's session-scoped keyboard and pointer movement. Do not use
   host `hyprctl`, the live `scripts/ui-test` helper, global `ydotool`, broad
   process kills, or the user's desktop as a fallback. Pointer clicks require a
   reviewed virtual-pointer implementation and a passing isolated click test.
6. Use the repository's `preview.png` as a fixture. For a preview, verify the
   session and desktop baseline, then exercise the visible Restore & close or
   Cancel path and confirm restoration and closure. A test-only permanent Apply
   requires a disposable destination within the private home. Record each
   unavailable step and stop the exact private session in all cleanup paths.

## Reproducible release run entry point

Use `scripts/private-desktop-release-run.zsh --candidate <full-40-character-sha>`
to create a private desktop and an evidence directory. The command exports the
selected Git commit, checks the two manifest IDs and entry points, stages the
products beneath that session's private Omarchy plugin directory, copies only
repository-owned fixtures, and writes a structured `report.json`. Pass
`--source-repo <local-checkout>` when the exact candidate commit is stored in
a different disposable checkout. There is no branch-name or nearby-commit
fallback. Use `--artifacts <empty-directory>` to choose a durable evidence
location. The run stops the exact `agent-desktop` session on normal exit, error, or handled signal;
logs and report artifacts remain in the evidence directory. The current runner
does not impose per-case timeouts because it does not yet execute lifecycle
cases. The command exits with status 3 when the report has incomplete or
blocked required evidence; inspect `report.json` for the exact reasons.

The report deliberately marks Omagen input, native document-portal URI return,
and lifecycle scenarios incomplete or blocked unless their observable native
readiness checks pass. A private compositor by itself is not proof that Omarchy
loaded the staged plugin. Require the private `shell listPlugins` record with
`pretty.omagen.bar.active == true`, corroborated by private layers and the
absence of the native fallback. The shared `omarchy-bar` layer name is not
identity evidence. Control input and Omagen input are separate checks; pointer
movement does not count as a click. A chooser simulation or direct path does
not count as a portal URI round-trip.

The private runner records `NoNewPrivs` when available. Do not change this
policy to make privilege escalation work; privilege-requiring operations may
be blocked by the runner policy. If document portal FUSE is unavailable, use a
separate isolated VM/runner with working FUSE for native chooser evidence. The currently
available Hyprland 0.57.2 runtime cannot satisfy the pre-0.57 matrix cell; that
cell stays `INCOMPLETE` until tested in its own provisioned private runtime.
See `scripts/private-desktop/matrix.json` for the required cells and flows.

The keyboard readiness probe focuses a dedicated Foot client, sends a unique
marker through the private Wayland socket, and checks the exact line read
from stdin. It then asks the verified private shell PID to summon Omagen.
The probe records the setup layer before sending delayed Escape and checks
that the same layer disappears. This establishes Escape delivery, with no
claim about Tab navigation, pointer clicks, or choosing an image.

This entry point currently runs startup and the keyboard probes. The pointer,
chooser, and lifecycle cases are listed in the report so missing evidence is
visible. Native executions of those cases still need to be added.

The private runtime provides isolation for trusted development fixtures; it is
not a security sandbox for untrusted code. Its private environment and service
configuration must be checked for each run.

## Full bar and monitor-move compatibility

When changing `pretty.omagen.bar`, test the release-specific host contract in
private Omarchy sessions. For the 4.6 / Hyprland 0.57 path, confirm the full
bar starts without the removed `ScreenMoveRemap` type error, inspect layers to
verify Omagen's selected bar is active, and move a private monitor to confirm
the surface follows without a forced unmap/remap pulse. For a supported
pre-0.57 session, confirm a valid `hyprctl version -j` result enables the
local remap guard and a monitor-origin change receives the old 200 ms settle
and 50 ms remap pulse. If the pre-0.57 environment is unavailable, record
that gap; the QML version-policy tests do not replace that compositor check.
Never use the maintainer's current desktop to test either version. Applying a
verified fix to that session is a separate deployment step and must happen
only after private tests and repository gates pass.

## Local release merge simulation

Use a disposable clone rather than modifying a working checkout or remote refs.
Record the exact `dev` and `main` SHAs and verify the `dev` checks first. In the
clone, generate a `release/*` branch from that `dev` SHA:

```zsh
python3 scripts/promote-product-docs.py --check-source
python3 scripts/promote-product-docs.py --check-release-version --release-version v2.0.4
python3 scripts/promote-product-docs.py --write --source-sha <full-dev-sha> --release-version v2.0.4
python3 scripts/promote-product-docs.py --check
python3 scripts/check-doc-links.py
```

Commit the generated README and provenance in the disposable clone. Test the
merge against the recorded `main` SHA. If generated `README.md` or
`.github/release-provenance.json` conflict, review and resolve them to the newly
generated release files, then verify the resulting tree and provenance. Test the
PR-style path too: merge the recorded `main` into the release branch, verify the
release head contains the exact `dev` SHA, then merge into a fresh local `main`.
Never silently resolve unrelated conflicts.

Run `scripts/verify-main-promotion.py` with the exact full `dev` and release
head SHAs, `scripts/promote-product-docs.py --check`, documentation link and
large-file policy checks, marketplace preflight against the `dev` source, the
full `scripts/v1-check.sh` gate, and the QML behavior suite. Use a temporary
HOME/XDG state and Qt 6; include the fixture imports used by
`.github/workflows/quality.yml`. Review a `review-required` preflight result;
it is not a blocking failure or a security certification. Local tests do not
create GitHub attestations, exercise hosted Actions, or replace a reviewed
stable promotion. Do not push, tag, or publish as part of a local simulation.

## Recorded local release test: 2026-12-04

The isolated test used `dev` `a1cb695764b428fa6ddba3690b3f4d7f84a9a914` and
`main` `1850265247a8b522332dbf907c09e983402cb0b0`. Release generation passed
version, projection, and link checks. The first local merge conflicted in the
README and release provenance; after resolving those generated files, the
PR-style merge and provenance check passed, and the resulting tree matched the
one used for validation. The Qt 6 package gate passed; the offscreen QML suite
passed 70 tests. Marketplace preflight returned `review-required` with no
blocking findings. A wrong release version and wrong source SHA were rejected.

This was not a complete desktop release validation. In the private compositor,
the staged bar and overlay appeared, but keyboard input did not move the setup
selection. A session-scoped pointer prototype moved the cursor but did not pass
its isolated click fixture; it must not be used as proven click support. The
private document portal reported a FUSE mount failure. The image chooser,
preview, Apply, Demo, recovery, and restore flows were not validated. `mdbook`
was unavailable, and hosted Actions were not run by the local simulation.

## Maintenance

When a change affects an Omagen flow, UI, backend or wire contract, package,
release process, or testing dependency, update the corresponding tests,
fixtures, automation, and this guide in the same change. If a test cannot be
updated or run, describe the gap and follow-up in the handoff. Recheck recorded
commands and evidence against the exact commit under test; historical results
are not evidence for a later release.
