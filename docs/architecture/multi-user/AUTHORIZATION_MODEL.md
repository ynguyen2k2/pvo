# Authorization and security model

**Status: DESIGN PROPOSAL v0.1 — 2026-12-18.** Option B (personal accounts with sharing) selected by owner; subsequent detailed defaults are engineering proposals, not approval of a new schema, contract or implementation. Baseline: main 58731efe0e2323cac9d8194d8dc9d7055916f110. Preserve approved v1.1 and existing M0 gates until explicitly superseded.

## Roles
Member (private workspace), publication owner and recipient (resource-relative, not global roles), restricted operator (provision, disable, recovery), DB migration/runtime/maintenance roles. No ordinary admin bypass of private content. Operator access to content only through exceptional separately authorized recovery process with audit. Authentication is necessary but not sufficient.

| Resource | Owner | Other account | Granted recipient | Operator |
| --- | --- | --- | --- | --- |
| Private items, forms, history, sources | Read/write via phase gate | Deny | Deny | Deny normal browsing |
| System catalog | Read | Read | Read | Controlled maintenance |
| Custom values | Read/write | Deny | Selected label only in projection | Deny normal browsing |
| Share publication | Manage own | Deny | Read current authorized projection | Lifecycle administration only |
| Grant | Create/revoke own | Deny | List own access; optional dismiss | Restricted suspension |
| Receipts, plans, jobs, export | Own only | Deny | Own only | Controlled recovery |
| Credentials and sessions | Own security actions | Deny | Own only | Provision/reset/disable; no password retrieval |

## Enforcement
Session resolves principal ID and credential version from server. Require trusted origin/CSRF for unsafe methods, existing cookie security, reauthentication for sensitive actions as reviewed. Load account-scoped private resource inside service/transaction, validate all referenced IDs, expected versions, lineage and final invariants; unauthorized private UUID returns indistinguishable not-found (authn/CSRF errors remain explicit). Search filters and counts before pagination; bind cursor/plan/artifact to account and query scope. Receipts scoped by account/key; replay only if authorization still valid and disclosure safe. Never allow recipient to use private /items or /nodes or history endpoints merely because a grant exists. Sharing reads join active publication, active grant and enabled accounts, return allowlisted DTO only; no global directory or private IDs. Grant checks on each server read; no-store; cancellation/invalidation of client data on revoke/account switch. Already delivered text cannot be revoked remotely.

For login, retain Argon2id, bound concurrent hashing and global abuse cap; evaluate per-account normalized-identifier and IP throttles with generic responses, bounded state, trusted proxy handling and fair scheduling. Don't choose arbitrary production limits without benchmark. Password reset increments version and revokes target sessions atomically; invitation provisioning avoids plaintext token persistence. Logs redact secrets, texts, URLs and account private data. Explicit tenant query plus restrictive DB role/RLS, fail closed on unset context; verify pooled connection account switch, direct SQL and all views. Background jobs authenticate scoped service context and revalidate owner before commit. Recovery remains quarantine until grants and erasure effects reconciled.
