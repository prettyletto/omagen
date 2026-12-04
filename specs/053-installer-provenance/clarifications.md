# Clarification Record: Verify Tester Installer Provenance

**Date**: 2026-12-04
**Spec**: [spec.md](spec.md)

## Outcome

No critical ambiguities detected worth formal clarification. Issue #53 defines the affected path and proposes GitHub attestation or reproducible-build evidence. Repository policy requires exact provenance and fail-closed behavior before execution. I selected an explicit interactive confirmation after verification because the bootstrap executes a fetched installer with host side effects.

## Coverage Summary

- Scope and actor: clear — a tester runs `scripts/install-branch.sh` for a full commit SHA.
- Evidence criteria: clear — both binaries must be bound to the expected repository, workflow, and selected source commit, or match a deterministic rebuild using the exact already-installed toolchain.
- Failure behavior: clear — missing or incomplete evidence, mismatches, toolchain unavailability, non-interactive invocation, or user decline stops before fetched code execution.
- Fingerprint meaning: clear — digests are displayed for identification only and cannot replace provenance or byte comparison.
- Host effects: clear — no fetched installer runs until verification and confirmation; earlier failure only cleans the temporary checkout.

No question was asked because the remaining implementation choices have a safe, testable default and do not change the issue's scope.
