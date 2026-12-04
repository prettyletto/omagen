# Feature Specification: Safe Uninstall and Recovery

**Feature Branch**: `codex/issue-52-safe-uninstall`

**Created**: 2026-12-04

**Status**: Approved for implementation (user delegated SDD decisions and approval)

**Input**: GitHub issue #52, “Documented removal path deletes bin/omagen before recovery can run and leaves state residue.”

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Remove Omagen safely (Priority: P1)

As an Omagen user, I can start removal through Omagen’s installed uninstaller so an active session is restored before the backend or its recovery data is removed.

**Why this priority**: Removing the backend first can leave a temporary theme, background, or shell state without the tool needed to restore it.

**Independent Test**: In an isolated temporary home, run the installed uninstaller with a fake active-session record and a recording backend. Verify recovery runs before either plugin is removed; make recovery fail and verify the plugin and Omagen state remain available.

**Acceptance Scenarios**:

1. **Given** an active session and a working installed backend, **When** the user runs the installed uninstaller, **Then** the uninstaller recovers and verifies the session before removing either plugin or Omagen state.
2. **Given** an active session and an unavailable, untrusted, or failing recovery backend, **When** the user runs the installed uninstaller, **Then** removal stops with an error and retains both plugin paths and recovery state.
3. **Given** no active session, **When** the user runs the installed uninstaller, **Then** inactive Omagen temporary resources are cleaned and both Omagen plugin packages are removed.

### User Story 2 - Remove Omagen-owned residue safely (Priority: P1)

As an Omagen user, I can remove the plugin and its Omagen-owned runtime residue without losing my permanent themes or unrelated files.

**Why this priority**: A complete removal should not leave inactive Omagen hooks, commands, settings, state, or cache behind, and it must not damage resources owned by the user or Omarchy.

**Independent Test**: Populate an isolated home with Omagen-marked and user-owned hooks, commands, settings, themes, and `shell.json`; run the uninstaller and compare each path and the native shell file before and after.

**Acceptance Scenarios**:

1. **Given** Omagen-owned hook, user-command, settings, state, and cache files, **When** removal succeeds, **Then** those Omagen-owned files are removed.
2. **Given** a hook or command at an Omagen-looking path without the Omagen ownership marker, **When** removal succeeds, **Then** the uninstaller preserves it.
3. **Given** permanent user themes, sibling settings, unrelated plugins, and native `shell.json`, **When** removal succeeds, **Then** Omagen does not directly rewrite `shell.json`; plugin registration changes are delegated to Omarchy.

### User Story 3 - Find the supported removal path (Priority: P2)

As an Omagen user, I can find one removal command in the product documentation that runs the recovery-aware uninstaller, which handles recovery before it asks Omarchy to remove the plugin directories.

**Why this priority**: Users need to follow the safe lifecycle order without discovering that the native package-removal command deletes the recovery executable first.

**Independent Test**: Review the current product README and getting-started removal sections, and verify both point to the installed `pretty.omagen` uninstaller and do not present direct plugin-manager removal as the standard path.

**Acceptance Scenarios**:

1. **Given** the product README or getting-started guide, **When** a user follows its removal instructions, **Then** they run the installed Omagen uninstaller, which recovers an active session before requesting native plugin removal.
2. **Given** the installed package was prepared through Omagen’s installer, **When** the user locates the removal command, **Then** the overlay package contains an executable uninstaller at the documented path.

### Edge Cases

- An active-session marker with a missing, non-executable, or symlinked backend must stop removal before plugin or state deletion.
- A successful recovery command that leaves the active-session marker in place must stop removal.
- An Omagen-looking hook or user command without the exact ownership marker must be preserved.
- Native `shell.json` remains host/user-owned. The uninstaller must not try to remove a bar object by guessing from a name or JSON shape; Omarchy remains responsible for its plugin references.
- Omarchy’s plugin manager has no package uninstall callback. Directly invoking `omarchy plugin remove` can bypass Omagen recovery, so the supported documentation path must invoke the installed Omagen uninstaller first.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The Omagen overlay package MUST contain an executable uninstaller at `${XDG_CONFIG_HOME:-$HOME/.config}/omarchy/plugins/pretty.omagen/uninstall.sh` after a full local package installation. A repository cloned by Omarchy’s plugin manager also includes the tracked uninstaller.
- **FR-002**: The supported user-facing removal instructions MUST direct users to run the installed uninstaller. The uninstaller MUST remove both `pretty.omagen` and the separate `pretty.omagen.bar` package after lifecycle recovery and cleanup.
- **FR-003**: If an active session exists, the uninstaller MUST use the installed backend to recover it before removing either plugin, Omagen state, or recovery tools. It MUST stop if the backend is unavailable or untrusted, recovery fails, or the active-session marker remains after recovery.
- **FR-004**: If recovery cannot be verified, the uninstaller MUST leave both plugin directories and Omagen state, cache, settings, and owned runtime integrations available for a later recovery attempt.
- **FR-005**: After recovery succeeds or no active session exists, the uninstaller MUST clean inactive Omagen temporary resources and remove Omagen-owned runtime hooks, the Omagen user command, Omagen settings, state, and cache.
- **FR-006**: Removal MUST preserve permanent user themes, unrelated plugins, sibling settings, and hooks and commands lacking an Omagen ownership marker. Omagen MUST delegate plugin registration changes to Omarchy and MUST NOT directly rewrite native `shell.json`.
- **FR-007**: Disposable-home behavioral tests MUST verify recovery ordering, refusal on failed or unverifiable recovery, package availability, Omagen-owned cleanup, and preservation of unrelated resources. The repository quality gate MUST pass.

### Key Entities *(include if feature involves data)*

- **Active session**: The durable marker and rollback record that determine whether the desktop must be restored before Omagen can be removed.
- **Omagen-owned integration**: A runtime hook or user command that carries the exact marker written by Omagen; a matching filename alone does not establish ownership.
- **Native shell configuration**: The user-owned Quattro `shell.json` configuration whose plugin references are managed by Omarchy.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Every successful removal restores an active desktop session before recovery capability is removed; every failed recovery leaves the session resumable.
- **SC-002**: A successful removal removes application-owned temporary and runtime data while preserving permanent themes and unrelated user and host resources.
- **SC-003**: Users can find the supported removal procedure in all current product guides and complete it using one command.

## Assumptions

- Omarchy’s supported plugin manager clones the repository into the plugin directory and does not run install or uninstall hooks. Omagen therefore cannot intercept a user who bypasses its uninstaller and directly invokes native removal.
- The supported removal command is the uninstaller shipped with `pretty.omagen`; it removes the separate full-bar package as part of the same operation.
- An already-applied theme or bar profile is user-selected persistent state. Without a live session transaction carrying exact ownership, it is preserved; Omagen must not guess which native `shell.json` object to remove. Omarchy may remove its own plugin registration references when the uninstaller asks it to remove a plugin.

## Verification

Verify acceptance scenarios in an isolated temporary home using recording stubs for the Omagen backend and Omarchy commands. Run `GOCACHE=/tmp/omagen-gocache ./scripts/v1-check.sh` and `omarchy plugin validate` when the native command is available. Do not run the uninstaller against the developer’s live Omarchy home.
