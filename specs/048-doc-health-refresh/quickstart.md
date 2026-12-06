# Quickstart: Validate the Health Refresh

## Evidence sources

From the repository root on `codex/issue-48-doc-health-refresh`:

1. Confirm `git rev-parse HEAD` equals the baseline SHA recorded in `research.md`.
2. Compare `docs/development/architecture-health.md` with `.github/workflows/quality.yml`, `scripts/v1-check.sh`, the 11 files under `qml/tests/`, and the two plan indexes.
3. Check the remaining markerless-session risk against `backend/internal/session/service.go`, `backend/internal/cleanup/service.go`, open issue #59, approved spec #047, and ADR-0007.
4. Check that the Demo path-ownership status is supported by current source/tests and spec #046 without claiming issue #46 is closed.

## Validation commands

```zsh
scripts/architecture-check.sh
python3 scripts/check-doc-links.py
GOCACHE=/tmp/omagen-gocache go test ./internal/session
git diff --check
```

`quality.yml` describes hosted QML behavior validation. `scripts/v1-check.sh` performs local QML syntax lint with `qmllint` when available; it does not execute `qmltestrunner`. This refresh does not claim a hosted QML test pass, a full Go-suite run, or new coverage percentages unless those checks are run separately and recorded with their result.
