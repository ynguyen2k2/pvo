# Repository impact analysis

**Status: DESIGN PROPOSAL v0.1 — 2026-12-18.** Option B (personal accounts with sharing) selected by owner; subsequent detailed defaults are engineering proposals, not approval of a new schema, contract or implementation. Baseline: main 58731efe0e2323cac9d8194d8dc9d7055916f110. Preserve approved v1.1 and existing M0 gates until explicitly superseded.

Reviewed main 58731efe0e2323cac9d8194d8dc9d7055916f110, with actual React routes, reference SQL, operational migrations, auth, form preview/edit, mutation, receipt, queries and transaction code. Source review, not penetration or runtime testing. 71 approved operations (38 P0, 33 P1), 4 enabled (login/session/logout/receipt), 67 gated. M0 FR-037/053/055/056/057 open despite successful CI and documented disposable database tests. Existing archived ZIPs remain untouched; the reference DDL and approval record were used, not an exhaustive extraction of every archived requirement.

| ID | Observed source | Impact / action |
| --- | --- | --- |
| MU-F01 | 00004_operations.sql: singleton UNIQUE CHECK | Remove only via approved forward migration; retain account IDs and scoped sessions. |
| MU-F02 | 001_schema.sql: no owner column or RLS | Account boundary across all 29 relations and views; shared system values explicit. |
| MU-F03 | form_preview.go: candidate query by language/text, not account | Scope exact/prefix/fuzzy candidates before ranking, limits or disclosure. |
| MU-F04 | mutation.go and catalog.sql: GetRevisionHead by subject UUID | Scope heads, form/history queries and final checks; reject foreign IDs without disclosure. |
| MU-F05 | cv_label_unique dimension/lower(label) global | Tenant custom label uniqueness; system label reservation policy. |
| MU-F06 | transaction.go: pg_advisory_xact_lock(70421,1) | Retain until safe lock design verified; later account locks plus maintenance barrier. |
| MU-F07 | http.go: global five login attempts/minute, one Argon2 slot | Design bounded account/IP/global controls; avoid enumeration and starvation. |
| MU-F08 | preferences.tsx shared localStorage key; WorkspaceRoutes cache cleared on unmount | Explicit account-keyed provider and cache, abort stale requests, test same-tab account changes. |
| MU-F09 | ProfilePage.tsx sample editing/password | Production account operations need approved APIs; retain operator reset until ready. |
| MU-F10 | No share routes/table or React workspace | New narrow publication model, distinct from private domain endpoints. |

Additional implications: system classification identities are global; revision and lineage queries can leak text/foreign UUIDs; database views and privileged functions must honor tenant restrictions; backup restore can resurrect revoked grants; operation receipts and export artifacts may retain content. Current single-owner design is not evidence of a live exploit. Preserve Argon2id, Secure HttpOnly session cookie, CSRF/origin checks, transactional receipts, stable IDs, revision/lineage invariants and recovery checks. See [table map](LOGICAL_DB_MODEL.md) and [71-operation matrix](API_DESIGN.md).
