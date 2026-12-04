# Quickstart: Release Version Consistency

## Prepare the forward `2.0.4` package snapshot

1. On an issue branch targeting `dev`, set `manifest.json.version`, `bar-manifest.json.version`, and `backend/internal/cli/cli.go`'s `BackendVersion` to `2.0.4`.
2. After the source changes are complete, build finalized package artifacts and verify them:

   ```zsh
   ./scripts/build-backend.sh --release
   ./scripts/verify-bundled-backend.sh
   GOCACHE=/tmp/omagen-gocache ./scripts/v1-check.sh
   ```

3. Confirm the full validation gate passes before merging the issue branch to `dev`. The release promotion must use the resulting exact `dev` SHA.

## Validate the promotion input

The product-docs workflow checks the requested version before creating a release branch. The equivalent local check is:

```zsh
python3 scripts/promote-product-docs.py \
  --check-release-version \
  --release-version v2.0.4
```

The check passes when both manifests and the bundled `omagen ping` report `2.0.4`. A mismatched version exits non-zero and writes no generated files.

After the exact source commit has passed the required gates, the maintainer runs **Product documentation promotion** with its full `source_sha`, `release_version: v2.0.4`, and a new `release/v2.0.4` branch name. The resulting release branch is reviewed through a manual PR into `main`; do not change the manifests or binaries on that generated branch.

## Verify stable provenance and tag

The stable quality gate reruns package checks and `verify-main-promotion.py`. After the reviewed merge to `main`, create `v2.0.4` only if it still does not exist, and point it to the exact merged `main` commit. Existing tags and old promotion records remain unchanged.

## Updater behavior

On the inspected Omarchy 4.5.0-3 installation, `omarchy plugin update` fetches the remote `HEAD` and compares commit IDs. It does not use the manifest version to decide whether a Git-managed plugin has an update.
