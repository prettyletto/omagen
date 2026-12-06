# Data Model: Orphan Session Recovery

## Orphan Candidate

A read-only projection of a validated session record discovered only when the
active marker is absent.

| Field | Type | Rule |
| --- | --- | --- |
| `session_id` | string | Required; valid session ID and equal to the containing directory name. |
| `created_at` | timestamp | Copied from the record for display; never used for selection or ordering decisions. |
| `workflow` | string | Existing validated workflow (`generate` or `theme-edit`); legacy records without a value display as `generate`. |
| `apply_phase` | string | Existing transaction phase (`none`, `prepared`, or `committed`); an empty persisted phase displays as `none`. |

Candidates are sorted for stable display only. Sorting MUST NOT choose a
candidate or change any resource. Records with invalid schema, mismatched IDs,
unsafe directory types, or unreadable contents are omitted and remain
untouched.

## Session Status

The existing status fields remain unchanged. Additive fields:

| Field | Type | Rule |
| --- | --- | --- |
| `recovery_required` | boolean | True only when the marker is absent and one or more valid candidates exist. |
| `orphan_candidates` | array of `Orphan Candidate` | Empty/omitted for a valid active marker or ordinary no-session state. |

Corrupt marker data returns the existing integrity error instead of a status
object. Status is read-only.

## Cleanup Result

The existing result fields remain unchanged. Additive fields:

| Field | Type | Rule |
| --- | --- | --- |
| `recovery_required` | boolean | True only when the active marker is absent and at least one valid orphan candidate exists. |
| `orphan_candidates` | array of `Orphan Candidate` | Lists every valid candidate; it does not imply a selection. |

When candidates are present, cleanup returns before removing any session,
candidate-owned, or unrelated path.

## Recovery State

Recovery selection uses the exact candidate `session_id`. The record is the
authoritative source for original theme/background and Apply state. The
operation's order is:

1. Candidate remains valid and marker remains absent.
2. Demo owner closes recorded session resources.
3. Apply owner resolves `prepared` state and verifies the outcome, without
   deleting the session record.
4. Session owner restores and verifies original theme, background, and any
   recorded bar baseline.
5. Preview owner removes the selected session's owned preview artifacts.
6. Session owner clears the selected record only after the preview owner has
   completed cleanup. The separately stored bar snapshot remains until record
   deletion succeeds; if snapshot cleanup then fails, recovery restores the
   record and snapshot for retry. If record deletion fails, it is restored in
   the same primary or legacy root that contained the candidate, avoiding
   ambiguous duplicate IDs. The orphan path does not create a new active
   marker.

On any error before step 6 completes, the record remains available and every
unselected candidate remains unchanged. Existing active-marker recovery keeps
its current transition rules.
