# Quickstart: Product Promotion Manual PR Handoff

## Maintainer Flow

1. Confirm the current `dev` head SHA and use the exact full SHA in the Product documentation promotion dispatch.
2. Enter the release version and a new `release/<version>` branch name.
3. Wait for the workflow run to complete. A successful run means the exact-source release branch and generated provenance were pushed; it does not mean a PR was opened.
4. In the run summary, follow the comparison link from `release/<version>` to `main`. Confirm the base and head before creating the PR.
5. Use the suggested title and copy the supplied body. Review the complete product code and generated stable README together.
6. Wait for stable CI to verify release provenance, the product README projection, documentation links, package checks, and marketplace preflight before merging.
7. Do not merge if `dev` moved after the recorded source SHA or if the generated projection is stale; restart promotion from the current validated `dev` head.

## Local Verification

```zsh
python3 scripts/test-product-docs-workflow.py
python3 scripts/test-product-docs-promotion.py
python3 scripts/promote-product-docs.py --check-source
python3 scripts/check-doc-links.py
PATH="/usr/lib/qt6/bin:$PATH" GOCACHE=/tmp/omagen-gocache ./scripts/v1-check.sh
```

The repository gate chooses `--check-source` on the `dev` branch and also runs the README projection fixture. The stable-only `--check` command is not used against the developer README in this checkout. The local checks do not run a hosted Actions dispatch. Inspect the workflow diff to verify that source validation and branch publication remain before the handoff summary and that the workflow does not request PR creation or approval authority.
