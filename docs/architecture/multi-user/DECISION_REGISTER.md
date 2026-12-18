# Successor architecture decision register

**MUA-10 review v0.2 — 2026-12-18.** Proposed successor baseline. No existing requirement, schema, API or acceptance result is superseded. Source baseline: main 58731efe0e2323cac9d8194d8dc9d7055916f110; design parent a5b96c2ee3aac4d48caf0420ecbdef1823846a18.

## Working decisions and closure requirements
Option B is selected by the user; details below are defaults proposed under the delegated design workflow. No automatic change to approved reference files.

| ID | Working decision | Reason / consequence | Closure required |
| --- | --- | --- | --- |
| MUD-01 | One private workspace per account; one modular monolith and PostgreSQL database. | No org/shared editing complexity. | Update RC-09/10 actor/scope; map FR-MU-01/02. |
| MUD-02 | Keep stable owner_account UUID, migrate singleton constraint after private scope is proven. | Reuse session/receipt/job account FKs. | Verify owner mapping; forward DDL and role tests. |
| MUD-03 | Invitation/operator provisioning initially; no public signup. | Minimize recovery and abuse exposure. | Define token/activation/disable policies and recipient handle rules. |
| MUD-04 | Explicit private vs system ownership. Preserve system history as system scope. | Seed SQL includes 51 classification identities, 51 revisions, 51 heads, one seed change set and 259 component/origin rows each. | Review successor schema representation and verify exact seed identity closure; never backfill system seeds to original user. |
| MUD-05 | Account-scoped queries, composite FKs, RLS as defense in depth. | Avoid foreign IDs and pooled context leakage. | Prototype RLS with actual least-privilege role, unset context, views and global-value exceptions. |
| MUD-06 | Custom labels unique within account/dimension; global reserved labels protected. | Independent topic/TMNRD vocabularies. | Define normalized collation/label reservation and concurrency; preserve baseline semantics. |
| MUD-07 | Read-only explicitly published versions for selected registered recipients. | No live private data access or collaborative editing. | Specify exact field projection, origin encoding, version and grant lifecycle. |
| MUD-08 | Publication is separate from domain identity and private /items API. | No cross-account domain edges or original UUID access. | Design distinct DTO, preview/commit and per-recipient revoke. |
| MUD-09 | Source archive/delete/merge suspends affected grants; erasure removes/redacts affected derived content. | Preserve ABR-026/030 and no silent republish. | Formal lifecycle matrix, transitive origins, historical payload/receipt handling. |
| MUD-10 | No copy, reshare, export, public link or automatic collection membership initially. | Avoid rights, lineage and revocation ambiguity. | Define selected-bundle limits; persistent collections separate gap. |
| MUD-11 | Retain global lock (70421,1), READ COMMITTED, atomic receipt, MaxConns=3 initial baseline. | SA-D06/PD-D08 binding; avoid premature lock redesign. | Benchmark and approve any later lock/pool revision; maintenance coordination. |
| MUD-12 | Existing private paths can be retained where compatible; successor version candidate TBD. | Single-owner semantics change; generated clients must be coherent. | Approve complete OpenAPI successor, error/phase/compatibility matrix before edits. |
| MUD-13 | Maintain backup quarantine and restore security reconciliation. | Older backups may contain erased data/revoked grants. | Approve independently retained security metadata, retention/erasure and fail-closed restoration policy; prove actual drill. |
| MUD-14 | Keep Adaptive Learning deferred; future state scoped to account. | Avoid premature telemetry and SRS changes. | ALR-01 review only. |
| MUD-15 | Use actual React source; isolate cache and preferences on account transition. | No mock-to-production replacement. | Browser/session tests and sharing UX review. |
| MUD-16 | Keep old performance and cost targets until rebaseline; multi-account benchmark is additional. | Current hardware capacity unverified. | Measure on actual host, cost check, approved SLO/hardware change if needed. |

## Blocking decisions before implementation
MUD-04/05/06 physical ownership representation and RLS validation; MUD-09/13 lifecycle, erasure and restore semantics; MUD-03 invitation/account closure; MUD-12 successor contract and traceability; MUD-16 workload/hosting and performance acceptance. Draft exact successor requirements and approved change records before executable SQL/API changes. Delegated design work may proceed without routine user prompts; this document does not claim independent approval or release acceptance.
