# Research: Verify Tester Installer Provenance

## Decision: Treat attestations and deterministic rebuilds as evidence; never treat displayed fingerprints as proof

**Decision**: The bootstrap accepts a GitHub artifact attestation only when GitHub CLI verifies the artifact digest and the expected repository, signer workflow, and exact source commit. If a complete attestation is unavailable, it uses a deterministic local rebuild from the selected source with the already-installed pinned Go toolchain and compares both executables byte for byte. If neither evidence route verifies both files, the installer stops. SHA-256 values are shown for identification and review, not accepted as provenance evidence.

**Rationale**: GitHub CLI supports policy checks for attestation signer workflow and source digest, in addition to the repository identity. GitHub documents that attestations are cryptographically signed provenance claims that include the workflow, repository, and commit, and also warns that attestations establish build origin rather than guaranteeing that source code is safe. A byte comparison independently shows that the shipped executable is the deterministic result of the selected source and pinned toolchain, but it is not CI provenance or a source-safety guarantee.

**Alternatives considered**:

- Print `sha256sum` or `go version -m` only: rejected because local metadata has no signed source/workflow binding and can be modified alongside the binary.
- Require GitHub attestations only: rejected because experimental/tester commits may not have an eligible attestation and some machines do not have GitHub CLI.
- Require a Go rebuild only: rejected because many tester machines do not have the pinned toolchain and the CI attestation path avoids that requirement for eligible commits.
- Continue after an interactive warning alone: rejected because explicit user consent does not prove that the binaries match reviewed source.

## Decision: Verify both binaries, and run no candidate helper during fallback

**Decision**: CI attests both `bin/omagen` and `bin/omagen-studio`. The fallback invokes verifier/builder scripts from the caller's existing checkout, passing the fetched checkout as data. It does not run `dev-install.sh`, `build-backend.sh`, or `verify-bundled-backend.sh` from the fetched checkout before verification.

**Rationale**: The installer copies both executables, and both are shipped runtime code. Attesting only one leaves an unverified binary in the package. Calling a candidate helper to verify candidate binaries would cross the execution boundary before verification.

## Decision: Require interactive confirmation after evidence succeeds

**Decision**: Print the exact commit, both fingerprints, and the evidence method, then require an affirmative terminal response before invoking the fetched installer. Refuse noninteractive invocations.

**Rationale**: The selected source can itself be unsafe even when its binaries match or have valid provenance. The tester needs to decide whether to execute that source after seeing which evidence was obtained.

## Primary sources

- `gh attestation verify` accepts `--repo`, `--signer-workflow`, `--source-digest`, and `--deny-self-hosted-runners`; these flags let the bootstrap enforce exact publisher and source constraints: [GitHub CLI verification manual](https://cli.github.com/manual/gh_attestation_verify).
- GitHub explains that attestations are signed claims linking artifacts to workflow, repository, and commit, and cautions that they do not guarantee source safety: [GitHub artifact attestations](https://docs.github.com/en/actions/concepts/security/artifact-attestations).
- The repository's pinned `actions/attest-build-provenance` action accepts a list of subject paths, so one workflow run can attest both executables: [pinned action.yml](https://github.com/actions/attest-build-provenance/blob/bd77c077858b8d561b7a36cbe48ef4cc642ca39d/action.yml).
- Local contract sources: `scripts/build-backend.sh`, `scripts/verify-bundled-backend.sh`, `.github/workflows/verify-bundled-backend.yml`, `docs/development.md`, and issue #53.
