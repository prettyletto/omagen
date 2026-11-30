
# Omagen Constitution

## Core Principles

### I. Issue-Linked, Specification-First Delivery
Every planned engineering change MUST have a corresponding issue and an approved
specification before implementation begins. The specification MUST define the
intended behavior, bounded scope, and testable acceptance criteria. Material
questions MUST be resolved before approval. The responsible human engineer
approves the specification package before implementation, and the implementation
MUST remain within that approved scope. Requirements changes require an updated
specification and renewed approval.

### II. Ownership-Aware Safety and Recovery
Operations that apply, cancel, quit, recover, preview, run Demo, or clean up
state MUST respect explicit ownership and preserve unrelated user resources.
The backend session record is authoritative for baseline, rollback, and
interrupted Apply state; interface state is a view and request coordinator.
User theme files, native shell configuration, compositor state, and backgrounds
are not Omagen-owned unless a session transaction recorded exact ownership.

### III. Bounded Architecture and Compatibility
Changes MUST respect Omagen's documented domain boundaries and compatibility
contracts. QML and the Go backend MUST preserve their established command,
JSON field, message, and exit-code contracts unless an approved specification
explicitly changes them. Palette, colorspace, contrast, and six-variant
generation semantics are protected contracts. Omarchy/Quattro owns native
shell and widget layout; Omagen's runtime bridge, shell effects, and bar
integrations are additive or explicitly opted into. The `pretty.omagen`
overlay/bar-widget plugin and `pretty.omagen.bar` full bar plugin retain
separate identities and ownership.

### IV. Testable Requirements and Verification
Acceptance criteria MUST be testable and tied to the requirements in the
approved specification. Bug fixes MUST include regression tests for the reported
failure. New or changed behavior MUST include behavioral tests that demonstrate
the acceptance criteria and relevant edge cases. If automated verification is
not feasible, the approved plan MUST explain why and define an alternative
verification method before implementation. Applicable repository quality gates
remain mandatory; their exact commands and procedures belong in operational
repository guidance.

### V. Controlled Release and Human Accountability
Changes promoted between experimental, integration, release, and stable
channels MUST retain traceable provenance and receive the required human
review. Release promotion MUST follow the repository's documented lifecycle
and evidence. Humans retain authority over implementation approval,
architecture decisions, release decisions, remote-resource creation, merges,
branch deletion, and history-altering version-control operations.

### VI. Simplicity and Justified Complexity
Implementations MUST favor the simplest solution that satisfies the approved
specification. New dependencies, abstractions, architectural layers, and
infrastructure MUST have a documented justification. Speculative generalization
and unrelated refactoring are prohibited.

## Additional Constraints

The constitution defines non-negotiable engineering principles. Repository
instructions define operational workflow, safety procedures, and quality-gate
commands. Architecture documentation describes current technical contracts.
Source code is evidence of current behavior, not authorization to override an
approved specification. Conflicts among these sources MUST be surfaced and
resolved before implementation.

Omarchy/Quattro retains ownership of native shell and widget layout. Omagen may
provide additive integrations or explicitly opted-in effects. User resources
MUST only be mutated or removed when exact ownership is recorded by an Omagen
session transaction.

## Development Workflow

Repository operating guidance defines the exact issue and branch conventions,
specification sequence, task format, readiness and completion checklists, and
validation commands. Those procedures MUST enforce these principles and may not
bypass human approval before implementation. A material requirements change
requires an updated specification and renewed approval before work resumes.

## Governance

This constitution supersedes local practices that conflict with its principles.
The responsible human engineer approves amendments. Each amendment MUST update
the version and last-amended date and summarize its impact. Version numbers use
semantic versioning: MAJOR for incompatible principle or governance changes,
MINOR for new principles or materially expanded guidance, and PATCH for
clarifications that do not change obligations.

Contributors and reviewers MUST assess proposed work for compliance with this
constitution. Any exception MUST be explicit, scoped, justified, and approved
by the responsible human engineer before implementation. Reviewers MUST raise
unresolved conflicts at the specification approval gate.

**Version**: 1.1.0 | **Ratified**: 2026-11-30 | **Last Amended**: 2026-11-30
