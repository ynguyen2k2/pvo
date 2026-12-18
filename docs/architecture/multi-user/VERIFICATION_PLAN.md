# Verification and release gates

**Status: DESIGN PROPOSAL v0.1 — 2026-12-18.** Option B (personal accounts with sharing) selected by owner; subsequent detailed defaults are engineering proposals, not approval of a new schema, contract or implementation. Baseline: main 58731efe0e2323cac9d8194d8dc9d7055916f110. Preserve approved v1.1 and existing M0 gates until explicitly superseded.

No new test run performed for this design PR. Existing main CI and disposable integration evidence is not multi-user acceptance evidence. Re-evaluate FR-037, FR-053, FR-055, FR-056, FR-057 without relabeling them complete.

| Gate | Evidence / acceptance |
| --- | --- |
| G-MU-01 Requirements | All proposal decisions, baseline traceability and migration/API review recorded; no unresolved critical ownership/erasure/security semantics. |
| G-MU-02 Schema | All 29 tables + ops mapped; fresh/populated migration; composite FK negatives, system/custom labels, history and lineage audits. |
| G-MU-03 Isolation | A,B,C synthetic accounts; identical text/labels; all 71 operations classified; foreign IDs, counts, duplicate candidates, cursor, plan, receipts, export, history, direct DB role/RLS and views denied. Verify missing context, transaction abort and pool reuse. |
| G-MU-04 Auth | Invites expiry/replay, disabled account, cookie/origin/CSRF, reauth, reset/revocation races, no enumeration, login burst fairness. |
| G-MU-05 Sharing | Exact selected projection, unselected private fields absent, third party denial, private edit not auto-published, stale plan and idempotency, revoke/re-publish races, source erasure, account disable, no copy/reshare/export, no private endpoint access. |
| G-MU-06 Concurrency | Two accounts writing, same-account stale heads, account/share lock order, duplicate keys, rollback and forced disconnect unknown commits, jobs and revocation. |
| G-MU-07 Recovery | Verified independent backup/restore, role isolation, epochs, sessions, receipt invalidation, revocation/erasure reconciliation and quarantine; existing RPO/RTO measured at representative volume. |
| G-MU-08 React | Real typed API, same-tab A->B switch, cross-tab session change, stale in-flight responses, drafts/cache/localStorage, unauthorized route, mobile 320/390/768/1440px, actual iPhone, keyboard/WCAG/Impeccable. |
| G-MU-09 Capacity | 10/25/50 concurrent activity scenarios, 1,000-account scale fixture with representative 10k items/account scenario; staged dataset and hardware disclosure, p95 latency/error, pool/memory/lock waits, no saturation or leaks against agreed SLO. |
| G-MU-10 Release | Approved M0 acceptance, successor traceability, reproducible Go/React builds, regenerated adapters, CI, security and migration evidence, pilot/rollback plan. No release claim based on build alone. |
Use Go race/vet/build, PostgreSQL 18 disposable real-role tests, Goose, sqlc/oapi-codegen/openapi-typescript, independent contract validator, React build and browser tests. Include every approved operation in automated or explicitly mapped negative tests before phase enablement. Test both HTTP and database enforcement; RLS cannot replace service authorization. Existing user data must never be fixture. Record versions/commands/outcomes and blockers in docs/IMPLEMENTATION_STATUS.md after real implementation. ALR-01 stays readiness, no learning telemetry.
