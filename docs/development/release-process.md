# Release and promotion process

Omagen uses one controlled promotion path:

```text
nightly → dev → release candidate → main → marketplace verification
```

## Branch contracts

- `nightly` is experimental development. It may be incomplete and does not
  require hosted CI on every push.
- `dev` is the protected integration branch. Pull requests targeting it run
  the full automated gate, including the marketplace preflight, and may create
  release candidates.
- `main` is the stable product branch. It contains the user-facing product
  README, demos, installation, usage, recovery, and release notes.

The root README is intentionally different by branch. `nightly` and `dev` keep
their developer README. Product-facing material is authored canonically under
[`docs/product/`](../product/README.md), then projected to the root during a
controlled release promotion. This keeps developer navigation stable while
making the stable branch present one coherent product.

Never promote `nightly` directly to `main`. A promotion pull request is the
audit boundary between each branch.

## Release states

A stable release follows these immutable states:

1. A reviewed `nightly` snapshot is promoted to `dev`.
2. Before candidate validation, the release version is set on `dev`: both plugin manifests, the Go backend version, and the finalized bundled binaries must describe the same package version. For example, the manifests and backend use `2.0.5`, while stable provenance and tags use `v2.0.5`.
3. The validated `dev` head receives a candidate tag such as `v2.0.5-rc.1`.
4. Candidate testing is repeated with a new tag whenever the source commit or package version changes.
5. The Product documentation promotion workflow creates a `release/*` branch from that exact `dev` head, projects the canonical product README to the repository root, pushes the branch, and reports a manual pull request handoff. The maintainer uses the workflow summary's comparison link, title, and review body to open one reviewed pull request into `main`.
6. The complete generated release branch, including all product code and product documentation, is merged into `main`.
7. The exact stable `main` commit receives the tag matching the validated package version. Create it after the stable promotion PR merges. Existing tags are immutable.
8. Only that exact full SHA is submitted to or updated in the Omarchy plugin marketplace.

`manifest.json` and `bar-manifest.json` are one source-wide plugin set. Their IDs, entry points, ownership, and versions must agree. The Go backend version and `bin/omagen ping` must match the manifest version, and both checked-in binaries must match deterministic builds of the backend source. The source package stores the version without `v`; candidate tags and `.github/release-provenance.json` include `v`.

Do not change package versions after a candidate has been approved. If source or version changes, restart candidate validation from the new exact `dev` head.

## Product documentation promotion

Product documentation is prepared in `docs/product/` on `nightly`, reviewed
and validated on `dev`, and is not copied into the developer README. When the
validated `dev` head is ready, run the **Product documentation promotion**
workflow from the repository's Actions page with:

- the exact full SHA of the current `dev` head;
- the release version matching the source package, such as `v2.0.5`; and
- a new `release/<version>` branch name, such as `release/v2.0.5`.

The workflow refuses a moved or mutable `dev` source and checks that the
requested `release_version` matches both manifests and `bin/omagen ping` before
creating or pushing a branch. It then projects the canonical README to the
repository root and records `.github/release-provenance.json`; the generated
release branch adds only those files. After a successful run, use the workflow
summary's comparison link, suggested title, and review body to create the pull
request manually into `main`. The workflow does not create or merge the pull
request or write directly to the protected stable branch. Stable-main
verification repeats the package/provenance version check.

On the installed Omarchy `4.5.0-3` system inspected for issue #54,
`omarchy plugin update` fetches `origin HEAD` and compares Git commit IDs. That
command does not use `manifest.version` as its update trigger. This evidence is
specific to the inspected command and version; it does not establish how a
separate marketplace page or another updater presents package versions.

## Required gates

The workflow preserves the existing required check names on `dev` and `main`.
Add **Release quality gate** to branch protection once its first hosted run
registers the check. The aggregate
passes only when the QML and docs jobs, the bundled package job, and marketplace
preflight succeed. Release tags run the same jobs. Candidate tags use the
`vX.Y.Z-rc.N` format and refer to reviewed `dev` history with package version
`X.Y.Z`. Stable tags use `vX.Y.Z` and must match both the packaged version
and the release provenance on the first-parent history of `main`.

Run the automated gate against the finalized package from zsh:

```zsh
OMAGEN_VERIFY_RELEASE_BINARIES=1 GOCACHE=/tmp/omagen-gocache ./scripts/v1-check.sh
python3 scripts/marketplace-preflight.py --report /tmp/omagen-marketplace-report.json
```

The marketplace preflight is deterministic and read-only. It binds its report
to the full Git SHA, plugin IDs, entry points, policy version, findings,
capabilities, and scan limits. It never executes plugin code or downloaded
content.

The outcomes are:

- `passed` — no findings or review capabilities.
- `review-required` — capabilities such as installers or bundled executables
  need explicit maintainer review.
- `needs-fixes` — a blocking finding, malformed repository, incomplete scan,
  or exceeded limit prevents promotion.

The preflight is not a security audit, certification, endorsement, or safety
guarantee. Omagen remains unsandboxed plugin code; release documentation must
describe what it can modify and how users can recover or uninstall it.

On a pull request targeting `dev`, the manifest comparison baseline is the
pull request's previous `dev` head. On a generated release pull request
targeting `main`, the baseline is the exact `sourceSha` recorded in
`.github/release-provenance.json`, not the older stable branch. This preserves
the intentional v2 addition of `pretty.omagen.bar` while still proving that
the stable projection did not alter the reviewed source-wide manifest set.

## Marketplace submission

After the stable `main` commit is immutable:

1. Confirm the repository root contains the manifest, README, license, and
   dependency documentation.
2. Run the preflight against the exact full 40-character `main` SHA.
3. Submit or update the marketplace listing using that SHA and the complete
   source-wide plugin ID set.
4. Preserve the marketplace submission form's required headings and checked
   ownership, installation, license, and safety acknowledgements.
5. Wait for compatibility validation and the automated security baseline.
6. Resolve `needs-fixes` findings in a new commit and restart validation.
7. For `review-required`, provide maintainer notes for the installer and
   bundled executables and request review only after the current report exists.
8. Never reuse a report after the repository changes.

Marketplace verification describes an exact snapshot. It does not certify the
plugin, and mutable upstream installation can differ from the reviewed commit.
Users must still inspect the source and decide whether to trust the plugin.

## Promotion checklist

- [ ] Current working-tree changes are reviewed and committed.
- [ ] The `main` security hardening for bounded file reads is preserved.
- [ ] Backend tests, race tests, vet, QML checks, and package checks pass.
- [ ] Demo cleanup proves session-owned path boundaries.
- [ ] Preview, Apply, Cancel, Quit, and Recovery paths are tested.
- [ ] Both supported Omarchy versions are tested on a real desktop.
- [ ] Fresh install, upgrade, uninstall, and rollback are tested.
- [ ] Both manifests and `bin/omagen ping` report the same release version, and both bundled binaries match deterministic builds of the backend source.
- [ ] The checked-in GLSL/QSB pairs pass `scripts/verify-shader-provenance.py`.
- [ ] Fresh-package validation passes from a clean Git-backed package fixture.
- [ ] Marketplace preflight is `passed` or has exact maintainer-approved
  `review-required` evidence.
- [ ] The canonical `docs/product/` source is complete and reviewed.
- [ ] The generated release branch records the exact `dev` SHA in
  `.github/release-provenance.json`.
- [ ] The developer README remains on `nightly` and `dev`; the projected stable
  product README is present at the root of `main`, with demos, screenshots,
  installation, upgrade, recovery, and release notes visible.
- [ ] Release notes describe capabilities, trust boundaries, limitations, and
  recovery.

## Branch protection

Configure GitHub repository rules so that:

- `dev` and `main` require pull requests and passing required checks.
- `dev` and `main` reject force-pushes and branch deletion.
- `main` promotion pull requests must use a generated `release/*` branch whose
  provenance points to the current exact `dev` head.
- Stable release tags can only be created from protected `main` heads.
- Required checks are dismissed when new commits are pushed.
- At least one maintainer approval is required for promotion.

These settings are repository-host configuration and cannot be enforced by a
committed workflow alone; the workflows include source-branch guards as a
second line of defense.
