# Stable multi-user backlog and milestone sequence

**Status: DESIGN PROPOSAL v0.1 — 2026-12-18.** Option B (personal accounts with sharing) selected by owner; subsequent detailed defaults are engineering proposals, not approval of a new schema, contract or implementation. Baseline: main 58731efe0e2323cac9d8194d8dc9d7055916f110. Preserve approved v1.1 and existing M0 gates until explicitly superseded.

| ID | Task | Priority / design state |
| --- | --- | --- |
| MU-01 | Define multi-user business requirements | P0 |
| MU-02 | Define registration and account provisioning | P0 |
| MU-03 | Review identity and ownership domain model | P0 |
| MU-04 | Design account-level data isolation | P0 |
| MU-05 | Review database foreign keys and uniqueness constraints | P0 |
| MU-06 | Review authorization across all 71 API operations | P0 |
| MU-07 | Redesign session concurrency and login protection | P0 |
| MU-08 | Define roles and permissions | P0 |
| MU-09 | Implement profile management | P1 |
| MU-10 | Implement password change and recovery | P1 |
| MU-11 | Implement account administration | P1 |
| MU-12 | Define account deletion and data export | P1 |
| MU-13 | Verify account-scoped search and caching | P0 |
| MU-14 | Verify cross-account data isolation | P0 |
| MU-15 | Conduct concurrency and load testing | P0 |
| MU-16 | Multi-user adaptive learning readiness | Future |
| MU-17 | Define sharing business rules | P0 |
| MU-18 | Design sharing ownership and permissions | P0 |
| MU-19 | Design sharing publications and grants | P0 |
| MU-20 | Design sharing API contracts | P1 |
| MU-21 | Design React sharing interfaces | P1 |
| MU-22 | Define sharing revocation and deletion behavior | P0 |
| MU-23 | Review collection persistence and membership | P1 |
| MU-24 | Define copy-to-Library and provenance semantics | Future |
| MU-25 | Design single-owner to multi-user migration | P0 |
| MU-26 | Review transaction locking strategy | P0 |
| MU-27 | Revalidate backup and recovery isolation | P0 |
| MU-28 | Update requirements and approval traceability | P0 |

| Milestone | Deliverable | State |
| --- | --- | --- |
| MUA-01 | Multi-user impact analysis | Source assessment recorded |
| MUA-02 | Business rules and functional requirements | Proposal drafted; review outstanding |
| MUA-03 | Multi-user domain model | Proposal drafted; review outstanding |
| MUA-04 | Conceptual database model | Proposal drafted; review outstanding |
| MUA-05 | Logical database model | Proposal drafted; review outstanding |
| MUA-06 | Physical database design and migration plan | Proposal drafted; review outstanding |
| MUA-07 | Authorization and system architecture | Proposal drafted; review outstanding |
| MUA-08 | API contract revision | Proposal drafted; review outstanding |
| MUA-09 | React UI/UX design for accounts and sharing | Proposal drafted; review outstanding |
| MUA-10 | Architecture approval and verification gates | 92 FR/NFR impact rows and threat review recorded; successor contract/physical design and approval gate open |
| MUA-11 | Multi-user backend implementation | Not started |
| MUA-12 | React/backend integration | Not started |
| MUA-13 | Security, isolation and performance verification | Not started |

ALR-01 remains proposed architecture readiness; existing FE, INTG, M0–M4 and Adaptive Learning IDs remain intact. Suggested order: design package MUA-02–09 -> MUA-10 review and reconcile approved baseline -> private-account migration/isolation first -> M0 revalidation -> core knowledge vertical slice -> read-only sharing -> account lifecycle/React completion -> verification. No endpoint activation before applicable M0 gates. Existing approved FR/NFR numbering remains unchanged. New BR-MU/FR-MU/NFR-MU IDs are proposals only.

Review artifacts: [traceability](REQUIREMENTS_TRACEABILITY.md), [decisions](DECISION_REGISTER.md), [work packages](IMPLEMENTATION_SEQUENCE.md). MU-01–28 and MUA-01–13 unchanged.
