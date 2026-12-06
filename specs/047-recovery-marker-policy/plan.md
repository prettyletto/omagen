# Implementation Plan: Recovery Marker Policy

**Branch**: `codex/issue-47-recovery-marker-policy` | **Date**: 2026-12-04 | **Spec**: [spec.md](spec.md)

**Input**: Policy decision requested by GitHub issue #47.

## Summary

This issue selects and records a fail-closed policy for a valid session record
whose active marker is missing or corrupt. A missing marker with records is
treated as an unresolved orphan state; cleanup preserves every session-scoped
record and resource, session start is blocked, and recovery requires an
explicit session ID. A corrupt marker remains an integrity error and blocks
mutation without guessing an identity. The policy is recorded in ADR-0007 and
as a test contract. Cleanup, status, session-start, and recovery code changes
are excluded and require a separate linked issue and approved specification.

## Technical Context

**Language/Version**: Go version from `backend/go.mod`; documentation is Markdown.

**Primary Dependencies**: Existing Go session, cleanup, Apply, and Demo services; no new dependency.

**Storage**: Durable Omagen state under the XDG state root; current session records, active marker, owner markers, and Demo state files.

**Testing**: Go unit tests for `session.Store.LoadActive`; the selected cleanup and recovery scenarios are an executable contract for the follow-up implementation issue.

**Target Platform**: Linux Omarchy/Quattro desktop.

**Project Type**: Go backend service within a QML desktop plugin.

**Performance Goals**: Recovery-state classification must remain bounded by the existing session directory scan; no benchmark target is needed for the policy-only change.

**Constraints**: Do not change cleanup/session behavior in this issue. Preserve current JSON and CLI compatibility. Mutations require exact session ownership and successful recovery verification.

**Scale/Scope**: Existing durable session records and resources; no new durable data model or migration is approved here.

## Constitution Check

- **Issue-linked, specification-first delivery**: Pass. The policy is specified for #47; any behavior change requires a separate linked issue and approved implementation spec.
- **Ownership-aware safety and recovery**: Pass. Missing or corrupt identity never authorizes deleting session-owned resources; Apply and Demo ownership stay in their existing backend services.
- **Bounded architecture and compatibility**: Pass. No QML or wire-contract changes are included. Recovery behavior stays in the backend lifecycle services.
- **Testable requirements and verification**: Pass. FR/SC items map to explicit marker and orphan test cases. The follow-up must add behavioral cleanup/recovery tests before implementation is complete.
- **Controlled release and human accountability**: Pass. No remote code changes, commits, or release actions are part of this artifact set.
- **Simplicity and justified complexity**: Pass. The policy adds no dependencies or persistence schema. It refuses timestamp-based guesses.

**Pre-design gate**: Pass. No constitution exception is needed.

## Phase 0: Research

See [research.md](research.md). Inspection of the current implementation shows
that `Store.LoadActive` distinguishes a missing marker from a corrupt one, but
`cleanup.Service.Run` currently runs cleanup when the marker is absent and can
remove valid session directories and their associated resources. The accepted
policy preserves recoverable records when identity is missing; this code
change is deferred to a separate issue.

## Phase 1: Design and Contracts

See [data-model.md](data-model.md) and
[contracts/recovery-marker-policy.md](contracts/recovery-marker-policy.md).
The contract names marker states, orphan candidates, and the ownership boundary
for Apply, Demo, preview, and session data. It provides test cases for the
future implementation. A passing session-store unit test is added here only to
guard the already-established distinction between a missing marker and a
corrupt marker.

### Repository Structure

```text
docs/adr/0007-missing-active-session-marker-policy.md
backend/internal/session/active_store_test.go
specs/047-recovery-marker-policy/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── tasks.md
├── contracts/
│   └── recovery-marker-policy.md
└── checklists/
    └── requirements.md
```

### Follow-up Boundary

After this policy package is reviewed, linked behavior issue
[#59](https://github.com/prettyletto/omagen/issues/59) owns the behavior
change. Its issue-specific approved specification must cover orphan candidate
discovery, recovery-required status, blocking a new session, cleanup
preservation, explicit selected recovery, and regression tests for prepared
Apply and persisted Demo state. The implementation issue must retain the
existing `session.Service`, `apply.Service`, `demo.Service`, and
`cleanup.Service` ownership boundaries. This plan does not authorize source
behavior changes in those packages.

**Post-design gate**: Pass. The selected policy is consistent with the
constitution and existing lifecycle contract. Implementation work is deferred
to the linked follow-up issue.

## Complexity Tracking

No constitution violations or new dependencies.
