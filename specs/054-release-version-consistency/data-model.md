# Data Model: Release Version Consistency

This feature validates existing release metadata; it adds no stored schema.

## PackageVersion

Represents the version included in one Omagen source package.

| Field | Source | Format | Constraint |
| --- | --- | --- | --- |
| `overlayVersion` | `manifest.json.version` | `MAJOR.MINOR.PATCH[-prerelease]` | Required; equals the backend version. |
| `barVersion` | `bar-manifest.json.version` | `MAJOR.MINOR.PATCH[-prerelease]` | Required; equals `overlayVersion`. |
| `backendVersion` | `bin/omagen ping` JSON `version` | `MAJOR.MINOR.PATCH[-prerelease]` | Required; equals both manifest values. |
| `backendSourceVersion` | `backend/internal/cli/cli.go` | Go string constant | Must match the packaged binary under the bundled-backend provenance check. |

## ReleaseProvenance

Binds one generated stable documentation projection to the exact source snapshot that was validated on `dev`.

| Field | Source | Constraint |
| --- | --- | --- |
| `sourceBranch` | `.github/release-provenance.json` | Must be `dev`. |
| `sourceSha` | `.github/release-provenance.json` | Full lowercase SHA of the exact validated `dev` head. |
| `releaseVersion` | Workflow input and provenance | `v` plus `PackageVersion`; must equal `"v" + backendVersion`. |
| `generatedFiles` | `.github/release-provenance.json` | Remains `README.md`; no schema expansion. |

## StableTag

An immutable Git tag created only after a reviewed release branch merges to `main`.

- A tag points to the exact stable commit that includes the package artifacts and matching provenance.
- Existing tags are never moved or rewritten.
- The `v2.0.4` tag does not exist at the start of this task; this implementation creates no tag.

## State progression

```text
Dev source version bump (2.0.4)
  → source/binary/manifests pass package gates
  → release workflow accepts v2.0.4 for the exact dev SHA
  → generated release branch adds README + matching provenance
  → reviewed PR merges to main
  → maintainer creates v2.0.4 on that exact main commit
```

A mismatch blocks transition to the generated release branch. The generator does not auto-correct an artifact version.
