# Candidate functional and quality requirements

**Status: DESIGN PROPOSAL v0.1 — 2026-12-18.** Option B (personal accounts with sharing) selected by owner; subsequent detailed defaults are engineering proposals, not approval of a new schema, contract or implementation. Baseline: main 58731efe0e2323cac9d8194d8dc9d7055916f110. Preserve approved v1.1 and existing M0 gates until explicitly superseded.

These FR-MU identifiers are new proposal IDs; they do not renumber the 59 approved FRs. Map each to approved FR/NFR/acceptance IDs in a successor traceability record before approval. FR-MU-01–09 and 13 are initial implementation candidates; 10–11 require account-lifecycle policy and may follow a controlled private pilot; 12 is readiness only.

| ID | Requirement | Rules | Acceptance example |
| --- | --- | --- | --- |
| FR-MU-01 | Provision and activate two or more independent accounts via restricted invitation/operator workflow | BR-MU-01/02 | Test A and B can sign in, disabled/expired invitation fails. |
| FR-MU-02 | Isolate all knowledge reads, writes, search, duplicate resolution and inherited contexts | BR-MU-03/04/05 | A and B use same text/custom label, neither sees other's IDs/counts. |
| FR-MU-03 | Scope revisions, redirects, plans, jobs, receipts and artifacts to account | BR-MU-05/13 | Foreign IDs yield safe not-found; same receipt key independent. |
| FR-MU-04 | Publish selected fields/items after preview and confirm | BR-MU-06/11/12 | Preview exactly matches committed sanitized projection; stale head rejected. |
| FR-MU-05 | Grant, list, read and revoke publication access for intended recipient | BR-MU-07/09 | Recipient reads authorized snapshot only; third party denied; revoke blocks new reads. |
| FR-MU-06 | Republish a new explicit version, with no implicit propagation | BR-MU-08 | Private edit leaves prior snapshot; update switches atomically. |
| FR-MU-07 | Invalidate shares on source lifecycle/erasure and account disable/closure | BR-MU-10/15 | Derived retained content removed/redacted under approved policy; restore cannot expose revoked data. |
| FR-MU-08 | Isolate account session, browser query/cache, drafts and settings | BR-MU-13 | Account switch and in-flight responses cannot display prior account. |
| FR-MU-09 | Support controlled operator account lifecycle and credential reset | BR-MU-02/14 | Reset revokes only target sessions; operator cannot casually browse content. |
| FR-MU-10 | Offer self profile/preferences and password management after contract approval | BR-MU-13/14 | No simulated success; session security and reauth tested. |
| FR-MU-11 | Provide private-only account export/deletion with approved lineage and retention policy | BR-MU-15 | No cross-account content or received snapshot in export; tombstone semantics preserved. |
| FR-MU-12 | Keep future learning data private without implementing ALR | BR-MU-16 | Architecture review only; no new learning endpoints. |
| FR-MU-13 | Maintain original capture/enrichment/history flows and gates under new scope | BR-MU-17 | Regression tests for old contracts and revised accepted baseline. |

## Quality requirements (proposed, not measured)
- NFR-MU-01: default deny at every resource boundary; no private fields, existence signals, counts or cursors leak across accounts. Zero cross-account access in negative test matrix.
- NFR-MU-02: account/session scoped cache and no private persistence on shared browser by default.
- NFR-MU-03: measure 10–100 initial accounts, benchmark 50 concurrently active clients, up to 1,000 registered and 10,000 items/account as scale scenario; record p50/p95/p99, memory, DB pools, lock waits, error rates. Not a capacity guarantee; agree SLO against target hardware.
- NFR-MU-04: retain existing consistency, history, receipt and normalization invariants; committed multi-step publication changes atomic.
- NFR-MU-05: recovery quarantines service until account ownership, epochs, revocation/erasure ledger and role isolation validated. Preserve original RPO/RTO requirements; don't invent replacements.
- NFR-MU-06: keyboard, touch, mobile Safari and WCAG 2.2 AA review; share confirmation names recipient and selected content.
- NFR-MU-07: audit security-relevant metadata with retention and redaction; avoid credentials, private content and raw invitation tokens in logs.
- NFR-MU-08: versioned additive interface where safe; incompatible changes explicitly approved, regenerated, contract-tested.
