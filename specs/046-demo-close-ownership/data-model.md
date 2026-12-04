# Data Model: Demo Close Ownership

- **Session**: validated session ID and the selected primary or legacy session directory. Its durable session record remains authoritative for session identity and baseline.
- **DemoRecord.session_id**: required requested session identity; must match the ID passed to Close.
- **DemoRecord.demo_dir**: required absolute saved path; must exactly match the selected session directory joined with `demo-scene`. It is compared as data and is never used as a removal path.
- **DemoRecord**: existing `demo-state.json` also contains owned-window addresses and workspace restoration fields. No JSON schema change is proposed. The loaded record file identity is retained for validation before removal.
- **ExpectedDemoDirectory.name**: the fixed `demo-scene` child of the selected session directory. It is either absent or a real directory; symlinks and other entry types are invalid.
- **Session root handle**: temporary in-process `os.Root` opened after checking the session directory entry. It anchors state reads, identity checks, Demo removal, and record removal. It is not persisted.
- **Close outcome**: missing record → successful no-op; invalid ownership → error before desktop actions and record retained; valid state → owned window close, prior workspace restore, Demo directory cleanup, then record removal; later identity/cleanup failure → error describing completed stages and record retained.
