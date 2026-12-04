# Tester Bootstrap Verification Contract

## Inputs

- `OMAGEN_TEST_COMMIT`: required full 40-character lowercase commit SHA.
- `OMAGEN_TEST_BRANCH`: informational hint only; it never selects fetched code.

## Verification order

1. Fetch and check out the requested exact commit, then compare `git rev-parse HEAD` with the requested SHA.
2. Print SHA-256 fingerprints for `bin/omagen` and `bin/omagen-studio`, stating they identify files and are not proof.
3. Verify both files with GitHub artifact attestations scoped to `prettyletto/omagen`, `.github/workflows/verify-bundled-backend.yml`, and the exact source SHA. The verification must use GitHub's live attestation lookup and require the SLSA provenance predicate and GitHub-hosted runner.
4. If both attestations do not verify, invoke only the caller checkout's deterministic verifier/builder in local-toolchain-only mode. Require the Go version pinned in the candidate `backend/go.mod` and byte-identical outputs for both files. Do not invoke helpers inside the candidate checkout.
5. If neither method verifies both files, abort.
6. Print the method and require terminal input exactly `yes` before running the candidate `dev-install.sh --skip-build`.

## Failure behavior

- Invalid SHA: exit 2, before fetching.
- Fetch, checkout, verification, local-toolchain, comparison, TTY, or confirmation failure: nonzero exit, temporary checkout cleaned, candidate scripts and binaries not executed.
- A file fingerprint or `go version -m` output alone never authorizes execution.

## CI contract

The eligible verified-build workflow attests both `bin/omagen` and `bin/omagen-studio` from the same commit after the reproducible package check passes.
