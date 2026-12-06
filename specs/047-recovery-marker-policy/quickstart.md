# Quickstart: Recovery Marker Policy

## Review the Selected Policy

1. Read [spec.md](spec.md) for the missing/corrupt marker behavior and scope.
2. Read [ADR-0007](../../docs/adr/0007-missing-active-session-marker-policy.md)
   for the durable recovery decision.
3. Read [the contract](contracts/recovery-marker-policy.md) for the
   implementation test matrix and current evidence boundary.
4. Keep cleanup and session behavior changes in linked issue
   [#59](https://github.com/prettyletto/omagen/issues/59) and its separate
   approved implementation specification.

## Verify This Policy Package

From the repository root:

```sh
cd backend
GOCACHE=/tmp/omagen-gocache go test ./internal/session -run TestLoadActiveDistinguishesMissingFromCorruptMarker
GOCACHE=/tmp/omagen-gocache go test ./internal/session
```

The first test demonstrates that absence is a non-error no-active result,
while malformed marker content is an integrity error. These tests do not
exercise cleanup preservation or explicit orphan recovery; those belong to the
follow-up implementation issue.

## Follow-up Verification Requirements

The implementation issue must add and run tests in `session`, `cleanup`,
`apply`, and `demo` for the scenarios in
`contracts/recovery-marker-policy.md`, then run from `backend/`:

```sh
GOCACHE=/tmp/omagen-gocache go test ./...
GOCACHE=/tmp/omagen-gocache go test -race ./...
GOCACHE=/tmp/omagen-gocache go vet ./...
```

Because recovery may close real Demo windows/workspaces and restore native
theme state, the follow-up also records live Omarchy/Hyprland checks if they
cannot run in CI or the development environment.
