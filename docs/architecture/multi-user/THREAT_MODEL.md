# Multi-user threat model and acceptance obligations

**MUA-10 review v0.2 — 2026-12-18.** Proposed successor baseline. No existing requirement, schema, API or acceptance result is superseded. Source baseline: main 58731efe0e2323cac9d8194d8dc9d7055916f110; design parent a5b96c2ee3aac4d48caf0420ecbdef1823846a18.

## Assets and boundaries
Private knowledge, identity/credentials, session/CSRF, custom values, source/media locators, retained revisions/lineage, plans/receipts/jobs/exports, publication snapshots/grants, audit, recovery copies. Trust boundaries: browser -> authenticated Go API -> account-scoped service/transaction -> PostgreSQL runtime role; operator/maintenance separately privileged; recipient receives a sanitized DTO, never direct owner table access. Treat all client IDs/filters/handles and imported content as untrusted. RLS proposed as defense in depth, not proof of safety; database owner and unrestricted definer functions must not be runtime paths.

| Risk ID | Threat / impact | Required mitigation and negative test | Severity |
| --- | --- | --- | --- |
| TM-MU-01 | Foreign UUID reads/writes (IDOR) | A/B/C fixtures; scope item/meaning/form/revision/source/operation/grant IDs; uniform not-found; no private field leakage. | Critical |
| TM-MU-02 | Duplicate/search/count/cursor inference | Account predicate before candidate generation, rank, counts, pagination; replay A cursor as B and compare foreign unique text outcomes. | Critical |
| TM-MU-03 | Cross-account reference or lineage poison | Same-tenant FKs, immutable identity scope, validated global catalog exception, reject foreign edge, merge, redirect and revision origin. | Critical |
| TM-MU-04 | RLS or pool-context bypass | Restricted non-owner runtime; no BYPASSRLS; fail closed unset/invalid scope; reuse pooled connection after abort/commit; views/definer function and direct SQL tests. | Critical |
| TM-MU-05 | Session confusion and stale requests | Principal-bound cache/drafts/provider, cancel in-flight requests, compare session changes and account switch across tabs; no prior account content rendered. | High |
| TM-MU-06 | Login abuse / enumeration / credential reset race | Argon2id bounded hashing; account/source/global throttles and generic errors; reset/disable only target account, race against admission and final write. | High |
| TM-MU-07 | Unauthorized publication or oversharing | Explicit allowlist preview, selected fields and recipients, same-account source dependencies, no private IDs/notes/locators/history; preview/commit equality. | Critical |
| TM-MU-08 | Grant revocation / republish race | One consistent authorization/projection read; atomic withdrawal/version switch, no subsequent server access after revoke; stale plan/receipt not redisclosed. In-flight and previously read content cannot be recalled. | Critical |
| TM-MU-09 | Erased content persists in versions, receipts or artifacts | Field-level transitive origin registry, redact/purge derived payloads, invalidate plans and shares; hold unsafe records unavailable; no resurrection via restore. | Critical |
| TM-MU-10 | Backup rollback resurrects revoked grants or erased content | Restore in quarantine, advance epochs and revoke sessions, reconcile independent durable security/erasure facts; if facts missing withhold affected data and shares pending approved recovery. | Critical |
| TM-MU-11 | Foreign export/import/job or replay | Bind artifacts/jobs/plans/cursors/receipts to principal; no foreign stable ID adoption; authorize download and final commit; independent idempotency key namespace. | Critical |
| TM-MU-12 | Untrusted content and URLs | Render text safely (no raw HTML injection); sanitize approved URLs, no arbitrary server retrieval of media, prevent link/locator disclosure; test imported hostile markup. | High |
| TM-MU-13 | Operator abuse / leaked logs and backups | Separate DB roles, no casual private browsing, audit limited metadata; protected backup encryption and key access; no content/credentials/tokens in logs. | High |
| TM-MU-14 | Resource starvation or deadlock | Keep approved global lock/pool initially, bounded jobs/request sizes, measure login and writer fairness, test independent accounts and rollback; no unsafe lock removal. | High |
| TM-MU-15 | Invitation leakage/recipient enumeration | High entropy single-use expiring token hashed at rest, exact recipient lookup, throttle; no public directory, avoid handle-existence disclosure where feasible. | High |

## Release evidence
Each risk needs positive and negative HTTP tests where applicable, real PostgreSQL role/constraint tests, and browser tests for UI state. Verify no cross-account content, references, counts or side-channel via differing error semantics. No guarantee of elimination of every timing side-channel; evaluate measurable enumeration risks. No attack was performed against live infrastructure. All risks are prospective in the new model, not findings of exploitation. Link to [API matrix](API_DESIGN.md), [verification gates](VERIFICATION_PLAN.md), [M0 review](M0_EVIDENCE_REVIEW.md).
