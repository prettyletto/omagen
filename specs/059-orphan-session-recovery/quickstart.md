# Quickstart: Orphan Session Recovery

These checks use the repository's test fixtures and temporary XDG state. Do
not run them against a live Omarchy profile.

## Focused verification

From `backend/`:

```sh
GOCACHE=/tmp/omagen-gocache go test ./internal/session ./internal/cleanup ./internal/apply ./internal/demo ./internal/preview ./internal/cli
```

The focused suite should prove the missing-marker candidate path, explicit-ID
selection, exact owner ordering, failure retention, and unchanged valid-marker
behavior.

From the repository root, verify the installed uninstaller's recovery guard:

```sh
./scripts/test-uninstall.sh
```

This covers primary and legacy session roots, symlinked roots into unowned
data, cleanup recovery results, a session appearing during cleanup, and the
shared mutation lock during plugin removal.

## Repository verification

```sh
GOCACHE=/tmp/omagen-gocache go test ./...
GOCACHE=/tmp/omagen-gocache go test -race ./...
GOCACHE=/tmp/omagen-gocache go vet ./...
```

From the repository root, run the packaging gate because backend sources
change:

```sh
PATH=/usr/lib/qt6/bin:$PATH GOCACHE=/tmp/omagen-gocache ./scripts/v1-check.sh
```

Use the Qt 6 tools path above so `qmllint` resolves to the supported Qt 6
version in environments where the default path also contains Qt 5 tools.

## Expected failure behavior

- Missing marker with valid records: status lists candidates; cleanup and
  begin do not remove or obscure them.
- Missing marker with multiple candidates and no recovery ID: no candidate is
  selected and all candidates remain unchanged.
- Corrupt marker: status or mutation returns the integrity error before any
  session or owner resource changes.
- Demo, Apply, baseline, verification, or preview failure: the selected
  session record remains available for another explicit recovery attempt.

Live Omarchy/Hyprland verification must confirm workspace/window close and
theme/background restoration on a disposable profile; it is not available in
this automated test environment.
