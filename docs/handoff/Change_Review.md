# PVO design consolidation v0.13 — candidate

## Decision status
Architecture v1.0 (Go/Chi) and API v1.0 are approved. UX v0.12 is the latest candidate including user-requested multilingual batch capture. This package prepares collective UX approval and an additive API/seed change; it does not infer approval of the eight UX decisions from a short continuation request. Approved SRS, database schema, requirements and their priorities remain authoritative; original files are not edited. Proposed UX-D09 batch capture/derived Inbox; UX-D10 shared language selection and catalog additions; UX-D06 incorporates Impeccable development guidance (not a runtime dependency).

## Traceability and sequencing
| Candidate change | Existing obligations | Milestone | Acceptance additions (not executed) |
|---|---|---|---|
| Batch of independent captures | FR-001/005/006/025/026/037/056/057/059, AC-FR-025/026, ABR-020/022/050 | M1 after M0 safety foundations | Blank and >50 rows blocked; preview no write; explicit per-row duplicate choices; same-language scope; atomic row and revision; unknown receipt; stop/resume; prior successes retained |
| Derived Inbox | FR-028/030/031/058, AC-FR-030/031/058 | M2 with production search (M1 batch may show committed results and item links) | active no-meaning query; enriched and hidden absent; archived/soft-deleted meaning rows count; predicate before cursor; unchanged pages stable; ordinary search unaffected |
| Language options | FR-004/005/006/025, ABR-001/007/008 | catalog seed in M0, capture in M1 | stable catalog IDs, language frozen per batch, no cross-language candidates, preserve raw script, unchanged English |
| Responsive refinement | applicable NFRs and UX-D01–08 | throughout frontend | keyboard/focus, mobile Safari, real API, error/empty/loading states |

M0=5 P0 FRs; M1=12; M2=16; M3=14 P1; M4=12 P1. No FR counts or priorities change. M1 may not claim the Inbox complete until the M2 query exists; the entire P0 release includes both. Detailed capture remains one atomic operation; a batch is a sequence of independent operations, not a change to atomicity. Existing P1 import, lifecycle and assisted extraction unchanged.

## Approval checklist
- UX-D01–08 (v0.12) plus Impeccable workflow; UX-D09 batch capture with 50-line trial limit, derived Inbox; UX-D10 English/Japanese/Vietnamese shared-language capture.
- Additive API candidate v1.1.0-rc.1 and language seed delta; no approved SQL DDL altered.
- Retain all verification gates, including generator compatibility, production security, database execution, real-device accessibility, native serialization, erase/recovery, cost and performance.
- Approve design direction then begin M0, not production certification.
