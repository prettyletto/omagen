# Research: Safe Uninstall and Recovery

## Findings and Decisions

### Omarchy plugin lifecycle

**Decision**: Keep uninstall orchestration in Omagen’s executable `uninstall.sh`, and document that users run it before any native plugin removal.

**Rationale**: The official [Omarchy Shell Plugins manual](https://omarchy.org/manual/shell-plugins/) says third-party plugins are cloned into `~/.config/omarchy/plugins/<id>/`, the manager does not execute install hooks, and removal disables then deletes a Git checkout. There is no package uninstall callback in this lifecycle that can run Omagen recovery before deleting `bin/omagen`. An invented manifest field would not add a supported hook.

**Alternatives considered**: A manifest pre-remove field (unsupported by the host); keeping direct `omarchy plugin remove` as the user path (removes the recovery executable before recovery); copying another recovery tool outside the plugin tree (new lifecycle surface and persistence not required when users run the installed uninstaller first).

### Package delivery

**Decision**: Include `uninstall.sh` in the full overlay payload installed by `install.sh`, and verify it is executable. Omarchy marketplace clones already contain tracked root files.

**Rationale**: The existing installer copies a curated set of root, QML, binary, bar-helper, and Demo files but omits `uninstall.sh`. Adding it to the same payload makes the documented path available when the checkout is materialized through that installer. The full-bar plugin remains separate and does not receive lifecycle authority.

**Alternatives considered**: Put an uninstaller in the full-bar package (wrong lifecycle owner); merge bar and overlay manifests (violates the package boundary); rely only on docs without shipping the file (fails for curated installs).

### Recovery and host-owned configuration

**Decision**: Reuse the current `uninstall.sh` recovery order and ownership-marker checks. Do not modify backend code, `shell.json`, or persistent applied theme profiles.

**Rationale**: `session.Service` and its durable session store own baseline and recovery. The current uninstaller already refuses to proceed when an active session cannot be recovered and verified. The bar-profile model and repository constitution make native `shell.json` user/host-owned; removal should ask Omarchy to update its plugin references and should not remove a bar object based on a guessed ID or shape.

**Alternatives considered**: Add a second recovery implementation in the shell script (duplicates transaction authority); remove a matching `bar` object directly (could delete user configuration); clear all of `shell.json` (destructive and outside Omagen ownership).

## Open Questions

None. Issue evidence, lifecycle contracts, package layout, and the host plugin manual resolve the design choices needed for this bounded change.
