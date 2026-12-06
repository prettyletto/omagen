# Research: Release Version Consistency

## Decision 1 — Set the package version on `dev` before candidate validation

The release documentation promotion is built from one exact `dev` SHA. It currently adds the projected root README and `.github/release-provenance.json`; it does not change manifests, backend source, or package binaries. The generated release branch is reviewed as that exact source snapshot. Versioning on `dev` before candidate validation keeps the validated package and stable provenance aligned without silently rebuilding product code during documentation promotion.

**Evidence**:

- `docs/development/release-process.md` requires exact `dev` source, synchronized manifests, and candidate validation before generating a release branch.
- `.github/workflows/product-docs.yml` checks the requested `dev` SHA, then stages only `README.md` and `.github/release-provenance.json`.
- `scripts/promote-product-docs.py` currently validates `releaseVersion` syntax but does not compare it with package artifacts.

**Alternative considered**: Change manifest versions and rebuild both executables inside the documentation-promotion workflow. Rejected because that would make the release branch's product source differ from the validated `dev` source and would require a second product build and verification during a workflow intended to materialize docs and provenance.

## Decision 2 — Use `2.0.4` as the forward package version

The latest `origin/main` promotion record is `v2.0.4`; both manifests and the backend in `origin/dev` still report `2.0.0`. Remote tags contain `v2.0.0` and its release candidates, but no `v2.0.4` tag exists; the only GitHub Release listed is a draft `v2.0.0`. Use `2.0.4` for the forward package correction so a future reviewed promotion can produce one coherent stable snapshot. Do not rewrite the existing main commit or any tag.

**Alternative considered**: Create or move a `v2.0.4` tag on the historical `main` promotion commit. Rejected because its package artifacts still report `2.0.0` and tags must represent the exact stable package commit. The only valid future tag is on a new, reviewed stable commit whose package and provenance versions agree.

## Decision 3 — Validate the release input against actual package artifacts

The repository already checks that the overlay manifest version matches `bin/omagen ping` and that the full-bar manifest matches the overlay manifest. The release workflow should additionally require `releaseVersion` with a leading `v` to normalize to those same values. The stable-main provenance verifier repeats this assertion as a defense-in-depth gate.

The backend version probe is the packaged `bin/omagen ping` response. `scripts/verify-bundled-backend.sh` remains responsible for proving that both checked-in executables match deterministic builds from the Go source. No new version authority or build dependency is needed.

## Decision 4 — Correct the updater claim without changing updater behavior

The installed system is Omarchy `4.5.0-3`. Its `/usr/bin/omarchy-plugin-update` source fetches `origin HEAD`, compares the installed `HEAD` SHA with `FETCH_HEAD`, fast-forwards when the SHAs differ, and validates the updated plugin. The command does not read `manifest.version`. Therefore the issue's claim that matching manifest versions prevent this command from offering updates is not supported. Keep this feature scoped to version/release metadata and describe the updater accurately.

## Existing remote tag baseline

This read-only baseline is used to confirm this issue does not rewrite prior tags:

| Tag | Tag object ID | Peeled commit (annotated tags only) |
| --- | --- | --- |
| `v0.1.0` | `78e791e6bc423639a006fc1b38b5f591dbbcf7a4` | `d10a52f5454b19eeadeeb1210321a11bd2686927` |
| `v2.0.0` | `3f5c0790b075b96f95b1d41595b5156b293027c7` | `6d90996253304485d2ebebdcb3e95439f35d03b3` |
| `v2.0.0-rc.1` | `420bd49097dbdbdc7a1cf27010897f5afbd85b` | `8d9b53386138172b6f652f769659922483d49101` |
| `v2.0.0-rc.2` | `8827fcf4014556d000a81eaabe6466f68a50e9bc` | `f0d78c6a47a4753d4b0126aec5c7f9c63a4cc169` |
| `v2.0.0-rc.3` | `c66fdb693503238c11cdb077bb293e09e886d8e9` | `c063a5d0642697336eef74c6e8ec0b9c08843752` |
| `v2.0.0-rc.4` | `96528aa23b163854c80097e71be5a7c281ea447a` | `338a6e52a62c0df31b1eb1f747de45fad2f487c2` |

## Current-state evidence

- `origin/main` commit `1850265247a8b522332dbf907c09e983402cb0b0` has provenance `releaseVersion: v2.0.4` and source SHA `e1f61624b78d2f4c9fc66cb26b2053fe365be2cb`.
- Both manifests and `backend/internal/cli/cli.go` on `origin/dev` report `2.0.0`.
- `scripts/v1-check.sh` compares `manifest.json.version` to `bin/omagen ping` and compares the overlay and full-bar manifest versions.
- Existing remote tags are `v2.0.0`, `v2.0.0-rc.1` through `v2.0.0-rc.4`, plus `v0.1.0`; no remote `v2.0.4` tag exists. Their tag-object IDs are recorded above as read-only baseline evidence; this task creates no tags.
- No source or tag mutation was made during this research.
