# Safe Uninstall Validation

## Prerequisites

- Bash, Python 3, Go from the repository’s pinned toolchain, and the checked-in backend binary.
- Run tests only under temporary homes. Do not run the uninstaller against the developer’s live Omarchy home.

## Focused Scenarios

From the repository root, run the installer command test and the uninstall behavior test:

```sh
./scripts/test-install-command.sh
./scripts/test-uninstall.sh
```

Expected results:

- A full installer places an executable `uninstall.sh` in `pretty.omagen` and the test can invoke it from that installed path even though it removes its own package directory.
- A recorded active session invokes backend recovery before host plugin removal.
- Missing, symlinked, failing, or unverifiable recovery leaves the overlay, full-bar package, and Omagen recovery state intact.
- Successful removal removes Omagen-owned settings, state, cache, hook, and user command, while test sentinels for unrelated resources survive.

## Repository Gate

```sh
GOCACHE=/tmp/omagen-gocache ./scripts/v1-check.sh
```

When available, the gate runs read-only `omarchy plugin validate`. Do not use a live `omarchy plugin remove` as an automated check; the tests stub host commands so they cannot affect the active desktop.
