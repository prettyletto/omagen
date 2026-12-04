# Quickstart: Verify Tester Installer Provenance

## Prerequisites

- A disposable Linux environment or test harness; do not run the branch installer against the active Omarchy host during automated checks.
- Bash, Git, Python 3, and `sha256sum`.
- GitHub CLI for attestation-backed validation, or the exact local Go toolchain pinned by the selected source for the fallback.

## Focused test

From the repository root:

```sh
scripts/test-install-branch.sh
```

Expected outcomes: attested success checks both files before prompting; a deterministic fallback checks both outputs; missing/invalid evidence, mismatches, missing toolchain, declined confirmation, and noninteractive execution never run the fetched installer.

## Repository gate

```sh
PATH=/usr/lib/qt6/bin:$PATH GOCACHE=/tmp/omagen-gocache ./scripts/v1-check.sh
```

Expected outcome: the full repository regression gate passes and includes the branch-installer test. The workflow contract confirms both executables are attested.

## Live install boundary

Do not execute the fetched installer on the current desktop as a test. The disposable test substitutes the installer and proves ordering. A tester who deliberately uses the real bootstrap must review the exact source commit, inspect the displayed evidence method, and enter `yes` at the prompt.
