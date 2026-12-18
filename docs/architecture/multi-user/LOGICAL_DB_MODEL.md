# Logical database design — 29-table ownership map

**Status: DESIGN PROPOSAL v0.1 — 2026-12-18.** Option B (personal accounts with sharing) selected by owner; subsequent detailed defaults are engineering proposals, not approval of a new schema, contract or implementation. Baseline: main 58731efe0e2323cac9d8194d8dc9d7055916f110. Preserve approved v1.1 and existing M0 gates until explicitly superseded.

| Existing table | Proposed ownership / integrity requirement |
| --- | --- |
| identity | Personal owner or explicitly system-scoped value; immutable scope; reservation survives erasure |
| language | Global read-only catalog |
| knowledge_type | Global read-only catalog |
| knowledge_node | Same account as identity; scope all lifecycle views |
| knowledge_item | Same account as node and canonical form; index account/language |
| semantic_context | Same account as node, context parent |
| meaning | Same account as node/context and item |
| usage | Same account as node/context and meaning |
| form | Same account as identity and item; duplicate search per account |
| item_type | Inherit item account, global type FK |
| classification_dimension | Global read-only catalog |
| classification_value | System or personal; same identity scope; normalized label uniqueness |
| dialect_language | Inherit value scope, global language |
| classification_assignment | Same account as context; global dimension |
| assignment_value | Same account as context; value must be system or same account |
| relationship_type | Global read-only catalog |
| linguistic_relationship | Same account as identity and both endpoints |
| source | Same account as identity |
| source_occurrence | Same account as identity, source and endpoint |
| capture_record | Same account as identity, item and optional occurrence |
| example_fragment | Same account as identity, context and optional occurrence |
| media_reference | Same account as identity and capture or occurrence |
| change_set | Explicit account; separate actor audit if operator |
| revision | Same account as subject, predecessor and change set (system seed history exception reviewed) |
| revision_head | Same scope as subject and matching revision |
| revision_component | Inherit revision scope; retained JSON fields not exposed |
| revision_component_origin | Same account as component/identity or narrowly permitted system origin |
| live_content_origin | Same account as container/origin or explicitly permitted global reference |
| identity_redirect | Same account and kind; preserve no-cycle, no-resurrection rules |

## Logical additions
- Adapt pvo_ops.owner_account in place; keep stable UUID and credential version, remove singleton constraint only after safe backfill. Do not create duplicate identity table.
- Reuse account-scoped session, operation_receipt (owner_id/key), operation_job and restore_epoch; review plans/artifacts and verifier keys. Account-level jobs cannot process foreign resource IDs.
- Candidate invitation, account_profile, account_preferences, publication, publication_version, publication_origin, share_grant, share_audit. Publication content may be versioned sanitized JSON projection with relational per-field dependencies; schema design must ensure erasure/revocation and auditing, not merely store arbitrary JSON.
- Use explicit tenant discriminator in personal hot-path tables; propagate via composite keys and FKs; inherited ownership acceptable only where constraints and policy tests prove equivalence. Use non-null scope for private rows; nullable system scope restricted to approved catalog identities. System change-set and history rules must be reviewed against seed data; cannot silently reassign global seeds.
- Derived views context_owner, node_visibility, effective_assignment and effective_value must scope joins and use safe execution roles; verify no privileged bypass.
- Classification values: per-owner normalized label uniqueness plus global system reservation; system values cannot be shadowed within a dimension until an explicit policy says otherwise. Same label in different accounts allowed. Keep approved normalization and case semantics; cross-scope reservation needs race-safe service/DB enforcement.
- Existing FK, history, lineage, cycle and lifecycle audits stay binding. Composite tenant FKs on all personal cross-links, including optional references and self relationships. Do not use cascade deletion to break permanent identity reservations.
