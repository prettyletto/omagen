# Release Version Contract

## Input and normalization

- The product-promotion workflow receives `release_version` in the form `vMAJOR.MINOR.PATCH` with an optional prerelease suffix.
- Package manifests and the backend report the same semantic version without the leading `v`.
- The normalized input must equal `manifest.json.version`, `bar-manifest.json.version`, and `bin/omagen ping`'s JSON `version` value.

## Promotion behavior

- A mismatch is a validation failure. The error identifies the artifact, its observed value, and the expected release version.
- The validation runs before the release branch is created or pushed and before `README.md` or `.github/release-provenance.json` is written.
- A successful promotion keeps the exact validated `dev` product source and adds only the generated stable README and provenance record.
- The provenance JSON schema remains unchanged. `releaseVersion` records the validated package version with a leading `v`.

## Stable-main verification

`verify-main-promotion.py` rejects malformed provenance, an invalid release version, a mismatch with either manifest, or a mismatch with the bundled backend ping version. Existing source-SHA and ancestry checks remain required.

## Tag behavior

The promotion workflow does not create or move Git tags. A maintainer creates a stable version tag only after the reviewed release branch is merged to `main`, and the tag points to that exact stable commit.
