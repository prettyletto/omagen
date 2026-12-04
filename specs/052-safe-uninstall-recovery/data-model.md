# Data Model: Safe Uninstall and Recovery

This feature adds no persisted data. The uninstaller consumes existing records and exact paths to decide whether it may proceed.

| Entity | Relevant attributes | Validation / ownership rule |
| --- | --- | --- |
| Active session | `active-session.json`, referenced session record | Backend session authority; if recovery cannot complete and the active marker remains, keep the package and state so recovery can be retried. |
| Recovery executable | Installed `bin/omagen` at the `pretty.omagen` package path | Must be a regular file, not a symlink, and executable before use. A successful command alone is insufficient; the active marker must be absent afterward. |
| Omagen runtime hook | Default or session-recorded hook path; first two lines contain Omagen’s exact header | Remove only a regular, non-symlink file carrying the exact Omagen marker. Preserve a same-named unmarked file. |
| Omagen user command | `$XDG_BIN_HOME/omagen-theme-set` or `$HOME/.local/bin/omagen-theme-set`; exact Omagen header | Remove only a regular, non-symlink file carrying the exact Omagen marker. Preserve a user-owned collision. |
| Omagen settings | `$XDG_CONFIG_HOME/omagen/settings.json` | Remove the Omagen settings file; preserve sibling files and directories in the `omagen` config folder. |
| Omagen state and cache | `$XDG_STATE_HOME/omagen/`, `$XDG_CACHE_HOME/omagen/` | Omagen-namespaced roots; remove only after active recovery has been verified and inactive cleanup succeeds. |
| Overlay and full-bar packages | `pretty.omagen`, `pretty.omagen.bar` | Two exact package IDs and paths; remove separately through the host package manager when available. |
| Native shell configuration | `$XDG_CONFIG_HOME/omarchy/shell.json` | User/host-owned. Omagen does not directly edit the document; Omarchy owns plugin-reference changes. |

## State Transition

```text
No active session ───────────────────────────┐
Active session -> backend recover -> verify  ├-> inactive cleanup -> remove integrations/packages/state
                 failure or marker remains ──┘   stop; preserve package and recovery state
```
