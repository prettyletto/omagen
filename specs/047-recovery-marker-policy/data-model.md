# Data Model: Recovery Marker Policy

This policy introduces no persisted schema or migration. These are the
existing records and resources used to decide whether cleanup is safe.

## Active Marker

| Field | Current representation | Policy |
|---|---|---|
| `session_id` | Required session identifier in `active-session.json` | Identifies the one active session only when the complete marker validates. |
| `created_at` | Required timestamp | Supports status display; it MUST NOT be used to infer active identity among orphan records. |
| Marker state | File may be present, absent, or invalid | Absent means no active identity is available. Invalid means integrity error. |

## Session Record

`session.json` is stored under the session directory and contains:

- `session_id` and `created_at` for record identity and inspection;
- `original_theme` and `original_background` for baseline restoration;
- workflow, source, generation, and preview linkage;
- `apply_phase`, `applied_theme`, `applied_generation`, `applied_variant`,
  `applied_display_name`, and `applied_backup` for pending Apply recovery;
- optional captured bar snapshot and style configuration used during restore.

A valid record without a valid active marker is a read-only orphan recovery
candidate. It is not proof of inactivity or permission to delete.

## Persisted Demo State

`demo-state.json` is session-scoped and records the session ID, workspace,
monitor identities, original workspace, Demo directory, owner token, and owned
window identities. `demo-scene/` contains the associated Demo workspace files.
Both remain until `demo.Service` closes the recorded resources successfully.

## Session-Scoped Owned Resources

The policy protects resources connected to an orphan through the validated
session ID or an exact owner marker, including:

- the session directory and its record;
- the session's preview alias;
- Apply staging, temporary, and replacement-backup data;
- persisted Demo state and Demo directory;
- protocol history keyed by that session ID.

Names or directory locations alone do not prove ownership. Invalid records,
unresolved owner markers, and resources outside an exact session boundary
remain untouched.

## Conceptual Orphan Candidate

An orphan candidate is a validated session record exposed for explicit
selection. It includes the session ID and enough read-only state to identify
its baseline, pending Apply phase, and persisted Demo ownership. This concept
does not prescribe a wire-field name; any API change belongs to the linked
implementation specification and must preserve existing JSON compatibility.
