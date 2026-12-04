# Clarification Outcome

**Feature**: [spec.md](spec.md)
**Issue**: [#52 — Safe uninstall and recovery](https://github.com/prettyletto/omagen/issues/52)
**Date**: 2026-12-04

No material questions remain. The issue establishes that recovery must run before package removal; the existing lifecycle contract makes the durable session record authoritative. The official Omarchy shell-plugin manual confirms that the plugin manager does not run install hooks and removes plugin directories directly, so Omagen’s supported path must run its packaged uninstaller first. The repository constitution and bar-profile contract establish that `shell.json` is host/user-owned and must not be edited by guessing at an Omagen-looking object. These constraints fix the scope and verification approach without needing a user choice.
