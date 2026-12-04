# Data Model: Promotion Handoff

No new persisted data model is introduced.

The workflow continues to accept the existing promotion request values:

- `source_sha`: full SHA of the validated `dev` head.
- `release_version`: release version used in generated documentation and PR text.
- `release_branch`: new `release/*` branch to publish.

The generated `.github/release-provenance.json` schema and fields are unchanged. The manual handoff reuses the request values in the run summary; it does not add a durable record or alter the provenance contract.
