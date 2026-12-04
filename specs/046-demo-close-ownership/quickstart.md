# Validation Guide

Run from `backend/` after implementation approval (the task is approved under the current user delegation):

1. `GOCACHE=/tmp/omagen-gocache go test ./internal/demo ./internal/session`
2. Verify focused tests cover an external sentinel, malformed or sibling saved paths, symlinked entries, zero fake desktop dispatches on invalid state, valid cleanup, missing Demo directory, missing record, primary/legacy session selection, and a path swap before removal.
3. Run `GOCACHE=/tmp/omagen-gocache go test ./...`, `GOCACHE=/tmp/omagen-gocache go test -race ./...`, and `GOCACHE=/tmp/omagen-gocache go vet ./...` from `backend/`.
4. Build finalized backend package artifacts with `scripts/build-backend.sh --release`, verify them with `scripts/verify-bundled-backend.sh`, and run `GOCACHE=/tmp/omagen-gocache ./scripts/v1-check.sh` from the repository root.
5. Record whether live Omarchy/Hyprland Demo close and workspace restoration were possible. Do not run live desktop mutation outside the repository's live UI testing procedure.

Expected behavior: invalid state fails before fake Hyprland dispatch and leaves the external sentinel and Demo record intact; valid owned state closes, restores, and cleans up; a post-action identity change reports completed stages and retains recovery state.
