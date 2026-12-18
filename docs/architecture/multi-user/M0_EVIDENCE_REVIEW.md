# M0 acceptance and benchmark reconciliation

**MUA-10 review v0.2 — 2026-12-18.** Proposed successor baseline. No existing requirement, schema, API or acceptance result is superseded. Source baseline: main 58731efe0e2323cac9d8194d8dc9d7055916f110; design parent a5b96c2ee3aac4d48caf0420ecbdef1823846a18.

## Five existing acceptance groups
The approved RC-09 milestones are M0=5 FR, M1=12, M2=16, M3=14, M4=12. Keep those IDs, phase assignments and dependencies. Source evidence from docs/IMPLEMENTATION_STATUS.md and existing CI is valid for the reported single-owner/disposable setup, not new multi-user acceptance. No new runtime test executed.

| Group | Existing evidence to retain | Multi-user evidence required | State |
| --- | --- | --- | --- |
| FR-037 / AC-FR-037 | History codecs, form-history/revision and rollback tests; baseline integrity audit. | Account-scoped subject/change set/lineage, system seed history, foreign heads/retained JSON denied; atomic publication dependencies. | OPEN |
| FR-053 / AC-FR-053 | Documented encrypted disposable restore rehearsal; roles, epoch and receipt invalidation. | Independent off-instance copy, all accounts/roles, revoke/erasure reconciliation, quarantine, representative dataset and measured RPO/RTO. | OPEN |
| FR-055 / AC-FR-055 | Real login/session/logout, password reset, strict adapter, browser CSRF and receipt checks. | Two-account login/provisioning/reset/disable, scoped resource authorization, RLS/pool role tests, fairness, actual HTTPS/device verification. | OPEN |
| FR-056 / AC-FR-056 | Validation, baseline audits, PostgreSQL receipt/disconnect and rollback evidence. | Foreign refs and scopes, safe errors, all final checks, same receipt key independent, stale grants and retry reconciliation. | OPEN |
| FR-057 / AC-FR-057 | Two-session stale/conflict and rollback evidence for existing operations. | Same-account competing edits, independent-account workload, revoke/publish/reset races, restore/maintenance ordering and no lost updates. | OPEN |

## Preserved performance baseline (approved RC-05)
Initial reference e2-micro: 2 shared vCPU, 1 GB RAM, backend/database together, one owner and 1–2 sessions, $0 target unverified; approved architecture MaxConns=3 and PostgreSQL max_connections=12 initially. Keep original small dataset (10k items, 15k meanings, 20k usages, 50k links, 100k classifications, 50k revisions); medium/large growth not initial release gates. Warm backend p95 ms targets: exact search 100; partial/open/quick capture/duplicate detection 300; fuzzy/multidimensional/save/direct relationships/history/compare 500; ordinary merge 2,000. Retain at least 100 warm measured executions per interactive scenario/concurrency as proposed original protocol, report P50/P95/P99, errors, cold separately and client timing separately. P1 import targets 1k/30s, 10k/5min provisional. RPO 24h, RTO 4h small dataset with independent backup; daily, 7 daily + 4 weekly points, protective backup. No automatic paid hosting, no hidden relaxation.

## Proposed additional benchmark
Start with 12 registered synthetic accounts (meets >10), exercise 1, 2, 5, 10 concurrent active sessions with realistic mixed read/write/login workloads and same-account conflicts. Then 25/50 sessions and 100/1,000 accounts as growth scenarios if hardware permits. Stage aggregate data volumes separately from account count; 1,000 × 10k items is 10 million items and is NOT a release target or tested capacity. Preserve original 1/2-session regression and report separate aggregate/per-account distributions, connection acquisition, CPU/RAM, disk/WAL, lock waits, fairness, backup cost and failure rate. Set new release concurrency and SLO only after evidence. Keep existing lock/pool until measured changes approved. No cloud provisioning or load testing live users.
