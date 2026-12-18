# Domain model and invariants

**Status: DESIGN PROPOSAL v0.1 — 2026-12-18.** Option B (personal accounts with sharing) selected by owner; subsequent detailed defaults are engineering proposals, not approval of a new schema, contract or implementation. Baseline: main 58731efe0e2323cac9d8194d8dc9d7055916f110. Preserve approved v1.1 and existing M0 gates until explicitly superseded.

## Aggregates
Account (stable ID, unique handle, credential version, enabled/closed state) owns one implicit personal workspace. Account is the principal, not a knowledge identity. Existing Item aggregate owns forms, meanings, usages, captures; context assigns approved classifications and fragments. Source and relationship entities retain existing semantics, all personal entities account-scoped. Global catalogs and system classification values are explicitly system-owned, not ownerless personal records.

Publication belongs to one owner, has versions, selected item/field projection and internal dependency lineage. Grant binds publication to one recipient account with active/revoked state and optional expiry. Recipient sees only published DTO; no access to source item ID or private revisions. Publication selection may be one item or a frozen bundle; no cross-account domain edge. Account preferences/profile are separate from knowledge; personal collection entity not assumed. Audit metadata and operation receipts are account scoped.

## Invariants
- D-MU-01: one immutable owner per private identity (even retired/erased), owner cannot be reassigned through normal writes.
- D-MU-02: all parent/child and relationship endpoints in same account; allowed global system classification references only; no personal-to-global lineage exception without explicit approved semantic rule.
- D-MU-03: canonical form belongs to item; stable IDs, inheritance, lifecycle, normalization, revision and origin rules unchanged.
- D-MU-04: every change set and all revisions/heads/retained components/redirects owned by same account; actor and owner separate in audited operator actions. No cross-account merges.
- D-MU-05: system catalog seeds/identities protected; custom value cannot be referenced by another account.
- D-MU-06: publication projection contains only allowlisted approved fields; internal dependency origins complete, owner-bound; no recipient-owned private data in projection.
- D-MU-07: active grant requires enabled owner/recipient and active publication/version. Recipient cannot change publication, grant or source.
- D-MU-08: publish/update/revoke/erase atomic with audit and expected versions; authorization rechecked in transaction.
- D-MU-09: account tombstone preserves permanent identity reservation without retaining unnecessary profile/credentials; exact erasure policy to review.
- D-MU-10: each future review unit and exposure belongs to an account, no cross-account learner data.
