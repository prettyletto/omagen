# Demo Close Contract

`demo close <session_id>` retains its existing command, success JSON shape, stdout/stderr routing, and exit codes.

- No Demo record returns the existing successful no-op result.
- A record whose session identity, exact expected `demo_dir`, session root, or `demo-scene` entry cannot be verified fails before window or workspace mutation. The state record and unrelated resources remain untouched.
- A valid record closes owned windows, restores the saved workspace, removes only the fixed session-relative `demo-scene` child, and removes the record last. An already-absent `demo-scene` remains a valid idempotent case.
- If directory identity changes after a desktop stage or rooted cleanup fails, Close returns an error using the existing stderr/exit-1 path. The message identifies completed stages and states that the Demo record was retained. No new JSON fields or command names are added.
