# Data Model: Verify Tester Installer Provenance

This is a packaging and command-flow change; it adds no persistent data format.

## PinnedCheckout

- `commit_sha`: required full lowercase 40-character commit SHA selected by the tester.
- `path`: temporary checkout directory used only by the bootstrap.
- `actual_sha`: Git commit resolved after checkout; must exactly equal `commit_sha`.
- `cleanup_owner`: the bootstrap's temporary root; only this root is removed on failure or completion.

## BundledExecutable

- `relative_path`: one of `bin/omagen` or `bin/omagen-studio`.
- `sha256`: computed fingerprint displayed for identification; not proof by itself.
- `present`: must be a regular executable file and not a symlink.

## VerificationEvidence

- `method`: `github-attestation` or `local-reproducible-build`.
- `covered_paths`: both bundled executable paths; a partial set is not sufficient.
- `attestation_constraints`: repository `prettyletto/omagen`, expected workflow path, exact source commit, SLSA provenance predicate, GitHub-hosted runner.
- `toolchain_version`: exact version from the selected source's `backend/go.mod` for local rebuild evidence; the installed local version must match.
- `comparison_result`: both candidate files compare equal to locally rebuilt outputs for local evidence.

## InstallationConfirmation

- `terminal_available`: required.
- `answer`: only an affirmative response continues.
- `decision`: accepted or declined; no persistent copy is written.

## State transitions

`unfetched → fetched → commit-checked → evidence-verified → confirmed → installer-executed`

Any fetch, SHA, evidence, or confirmation failure transitions to `aborted → temporary-root-cleaned`, without installing or executing candidate code.
