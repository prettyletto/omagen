# Implementation Plan: Safe Uninstall and Recovery

**Branch**: `codex/issue-52-safe-uninstall` | **Date**: 2026-12-04 | **Spec**: [spec.md](spec.md)

## Summary

Keep `uninstall.sh` as the single lifecycle-aware removal authority. Make its successful recovery branch return success explicitly after the active marker is verified absent, copy it into the installed `pretty.omagen` overlay package as an executable, direct all current user-facing removal instructions through that installed command, and add disposable-home tests for ordering, recovery refusal, package cleanup, and ownership boundaries. Do not add a manifest uninstall hook: the Omarchy plugin manager does not execute plugin lifecycle hooks. Do not change the backend or directly edit native `shell.json`.

## Technical Context

**Language/Version**: Bash for the existing installer/uninstaller and shell tests; no backend source changes.

**Primary Dependencies**: Omarchy plugin manager, the installed `bin/omagen` recovery/cleanup commands, and existing POSIX/GNU userland utilities. No new dependencies.

**Storage**: XDG config, state, cache, and user-bin locations already used by `uninstall.sh`.

**Testing**: `scripts/test-install-command.sh`, new `scripts/test-uninstall.sh`, fresh-package validation, documentation projection checks, native `omarchy plugin validate` when available, and `GOCACHE=/tmp/omagen-gocache ./scripts/v1-check.sh`.

**Target Platform**: Omarchy Quattro on Linux.

**Project Type**: Shell plugin package and user-level lifecycle command.

**Performance Goals**: Not applicable; removal is a one-time local operation.

**Constraints**: Recovery must finish and the active-session marker must disappear before any plugin or Omagen state is removed. If recovery cannot be verified, fail closed. Keep the two plugin IDs separate. Remove only exact Omagen package paths and marked runtime integrations. Let Omarchy own plugin registration changes and never directly rewrite `shell.json`. Direct native CLI removal remains capable of bypassing Omagen because there is no host uninstall callback; documentation must use the installed uninstaller.

**Scale/Scope**: One installed Omagen suite per user. Changes are limited to the overlay install payload, product/removal documentation, package tests, and the validation-gate registration for those tests. No new persistent data format, backend command, manifest field, or binary is introduced.

## Constitution Check

| Principle | Assessment |
| --- | --- |
| Issue-linked, specification-first delivery | Pass: issue #52, approved spec, clarification outcome, plan, tasks, and consistency review precede implementation under delegated SDD authority. |
| Ownership and recovery | Pass: reuse the current uninstaller’s durable-session recovery guard and marker checks; preserve unmarked integrations, permanent themes, and native host configuration. |
| Bounded architecture and compatibility | Pass: lifecycle remains in `uninstall.sh`; `pretty.omagen` and `pretty.omagen.bar` remain separate; no backend or wire changes. |
| Testable requirements and verification | Pass: disposable-home tests cover recovery ordering/failure and ownership boundaries; the package and repository gates verify delivery. |
| Controlled release and human accountability | Pass: changes stay on the issue branch from `origin/dev`; no commit, push, PR, or host mutation is part of this task. |
| Simplicity | Pass: no manifest extension, new abstraction, or dependency; ship the already-maintained removal script. |

## Research and Design

See [research.md](research.md), [data-model.md](data-model.md), [contracts/uninstall.md](contracts/uninstall.md), and [quickstart.md](quickstart.md).

The overlay package is the only package that carries `uninstall.sh`, because it also owns the installed recovery backend. A full source-checkout install must copy the script and make it executable; an Omarchy marketplace install already clones the tracked repository contents into the overlay path. The installer must include the new file in its symlink rejection checks.

The uninstaller remains responsible for the established sequence: check the durable active-session marker; require a regular, non-symlink executable recovery binary; recover; verify the marker is gone; clean inactive Omagen temporary resources; remove marked runtime integrations; ask Omarchy to remove each separate plugin; then remove Omagen-owned state, cache, and settings. The existing successful-recovery branch currently falls through with a non-zero function status after the marker disappears; change it to return success explicitly so shell `errexit` does not abort the removal sequence. Keep transaction logic in the backend and do not move it to QML.

### Test design

| Requirement | Verification |
| --- | --- |
| FR-001 | `scripts/test-install-command.sh` asserts the installed overlay contains an executable `uninstall.sh`; run it from that installed path and confirm the process finishes after removing its directory. `scripts/test-fresh-package.sh` checks the repository package also contains the executable for direct Omarchy Git clones. |
| FR-002, SC-003 | Review and static-check the product README and getting-started guide: both direct users to one installed command; product docs do not prescribe direct native removal. |
| FR-003, FR-004, SC-001 | A temporary-home test records backend calls and native remove calls. Verify recovery precedes removal; missing, symlinked, failing, and unverifiable recovery each exit non-zero without deleting either package or Omagen state. |
| FR-005, FR-006, SC-002, SC-003 | Temporary-home success cases verify marked hooks/commands and Omagen state/cache/settings are removed, while unmarked integrations, sibling settings, unrelated plugins, permanent themes, and `shell.json` remain unchanged by Omagen. |
| Product documentation projection | `scripts/promote-product-docs.py --check-source` and the product documentation tests. |
| Repository quality gate | Run `scripts/v1-check.sh`; it also runs `omarchy plugin validate` when the command is available. No live plugin removal is performed. |

## Project Structure

```text
install.sh                                      # copy/chmod uninstaller in full overlay payload; reject a symlinked target
uninstall.sh                                    # explicitly return success after verified session recovery
scripts/test-install-command.sh                 # assert package delivery and invoke from installed path
scripts/test-uninstall.sh                       # temp-home recovery, refusal, cleanup, and ownership behavior
scripts/test-fresh-package.sh                   # verify direct Git-clone package includes executable uninstaller
scripts/v1-check.sh                             # include the uninstall behavioral test in the required gate
README.md                                       # development removal route
docs/product/README.md                          # canonical stable removal route
docs/product/getting-started.md                 # user removal route
docs/architecture/product-boundaries.md         # record uninstaller in overlay payload
specs/052-safe-uninstall-recovery/               # approved requirements and validation artifacts
```

**Structure Decision**: Keep package lifecycle in the existing root installer/uninstaller scripts and test them as user commands under temporary XDG roots. Product docs are updated at the canonical `docs/product/README.md` source; the root README remains the contributor-facing file on `dev` and is not regenerated.

## Post-design Constitution Check

Pass. Removal continues to use the backend session authority and the Omarchy plugin manager’s ownership of native registration. It does not infer ownership from an Omagen-looking path, alter palette/generation behavior, combine the plugin products, or add an unsupported host hook. The task remains reviewable and reversible without touching the live desktop.
