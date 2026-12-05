# Clarifications

No material clarification questions were needed. The reported failure, target release (Omarchy 4.6), affected product (`pretty.omagen.bar`), and upstream removal are specific.

The compatibility scope preserves the existing monitor-remap workaround when a validly detected Hyprland version is before 0.57 while disabling it on 0.57 and newer. The one startup probe's command failure, truncated output, or malformed JSON leaves the guard disabled and emits a warning; this avoids a forced blink on Omarchy 4.6, with the documented trade-off that older systems lose the workaround until the shell restarts and the probe succeeds.

Implementation approval is covered by the maintainer's earlier instruction delegating Spec Kit decisions and approval for this repository work.
