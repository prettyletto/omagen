# Uninstall Command Contract

## Supported Entry Point

Run the executable uninstaller in the installed overlay package:

```sh
"${XDG_CONFIG_HOME:-$HOME/.config}/omarchy/plugins/pretty.omagen/uninstall.sh"
```

This command runs recovery and cleanup, then requests native removal of both packages. Do not invoke `omarchy plugin remove` directly as the first step: the native plugin manager does not run an Omagen pre-remove action.

## Required Sequence

1. If `active-session.json` exists, require the installed `pretty.omagen/bin/omagen` to be a regular, non-symlink executable.
2. Run `omagen session recover` and require success plus removal of the active-session marker.
3. Run inactive Omagen cleanup while the installed backend remains available.
4. Remove only runtime hooks and user commands carrying Omagen’s exact ownership marker.
5. Ask Omarchy to remove the two separate plugin IDs. If Omarchy is unavailable or does not remove an exact package path, the current uninstaller may remove only that path.
6. Remove Omagen settings, state, and cache. Preserve permanent themes, unmarked integrations, unrelated plugins, sibling settings, and user/host shell configuration.

## Failure Behavior

- On an unavailable/untrusted recovery executable, failed recovery, or remaining active-session marker, exit non-zero before removing either plugin or Omagen state, cache, settings, or owned runtime integrations.
- A successful recovery must be verified by the durable marker disappearing; process exit status alone is not sufficient.
- Invalid arguments print usage and exit with status 2.
- A successful uninstall exits with status 0.

## Compatibility

The command uses existing backend `session recover` and `cleanup` operations. No Go JSON contract, manifest schema, or backend exit contract changes.
