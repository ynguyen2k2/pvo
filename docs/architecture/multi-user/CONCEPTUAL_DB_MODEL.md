# Conceptual data model

**Status: DESIGN PROPOSAL v0.1 — 2026-12-18.** Option B (personal accounts with sharing) selected by owner; subsequent detailed defaults are engineering proposals, not approval of a new schema, contract or implementation. Baseline: main 58731efe0e2323cac9d8194d8dc9d7055916f110. Preserve approved v1.1 and existing M0 gates until explicitly superseded.

The diagram is conceptual; no SQL applied.

```mermaid
erDiagram
    ACCOUNT ||--o{ PERSONAL_IDENTITY : owns
    ACCOUNT ||--o{ CHANGE_SET : owns
    ACCOUNT ||--o{ SESSION : authenticates
    ACCOUNT ||--o{ RECEIPT : reconciles
    ACCOUNT ||--o{ PUBLICATION : publishes
    PUBLICATION ||--o{ PUBLICATION_VERSION : versions
    PUBLICATION ||--o{ SHARE_GRANT : grants
    ACCOUNT ||--o{ SHARE_GRANT : receives
    PUBLICATION_VERSION ||--o{ PUBLICATION_ORIGIN : depends_on
    PERSONAL_IDENTITY ||--o{ PUBLICATION_ORIGIN : source
    PERSONAL_IDENTITY ||--o{ REVISION : has
    ACCOUNT ||--o| ACCOUNT_PROFILE : has
    ACCOUNT ||--o| ACCOUNT_PREFERENCES : has
```

System catalogs exist independently of accounts. Existing identity remains globally unique; add ownership discriminator to personal/system identities. Preserve existing single-owner relation structure. Publication origins reference only the publisher's private identities (or explicitly allowed global catalog references); they are not exposed to recipients. Sharing is read authorization to a projection, not joint ownership of source items. Account lifecycle, invitation, audit and backup/restore metadata are operational concepts. Entity count is not a committed table count; normalize publication content and lineage in logical design. No separate tenant database or workspace table needed for one workspace/account.
