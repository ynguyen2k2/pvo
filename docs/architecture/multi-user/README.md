# Multi-user architecture — Option B

**Status: DESIGN PROPOSAL v0.1 — 2026-12-18.** Option B (personal accounts with sharing) selected by owner; subsequent detailed defaults are engineering proposals, not approval of a new schema, contract or implementation. Baseline: main 58731efe0e2323cac9d8194d8dc9d7055916f110. Preserve approved v1.1 and existing M0 gates until explicitly superseded.

## Scope and decision authority
The user selected personal accounts with sharing and authorized continued design work without intermediate approval prompts. This records working design defaults for review, not a waiver of approved requirements, migrations, contracts or security gates. Use actual React source under frontend/src, not the standalone prototype. Keep one modular Go/Chi application and PostgreSQL 18 database, shared catalogs and separate private accounts. Initial release: invitation/operator-provisioned users; explicitly published, revocable, read-only snapshots to registered recipients. No public links, collaborative editing, copying, or adaptive learning implementation.

## Reading order
- [IMPACT ANALYSIS](IMPACT_ANALYSIS.md)
- [BUSINESS RULES](BUSINESS_RULES.md)
- [FUNCTIONAL REQUIREMENTS](FUNCTIONAL_REQUIREMENTS.md)
- [DOMAIN MODEL](DOMAIN_MODEL.md)
- [CONCEPTUAL DB MODEL](CONCEPTUAL_DB_MODEL.md)
- [LOGICAL DB MODEL](LOGICAL_DB_MODEL.md)
- [PHYSICAL DB DESIGN](PHYSICAL_DB_DESIGN.md)
- [AUTHORIZATION MODEL](AUTHORIZATION_MODEL.md)
- [SHARING MODEL](SHARING_MODEL.md)
- [API DESIGN](API_DESIGN.md)
- [REACT DESIGN](REACT_DESIGN.md)
- [MIGRATION PLAN](MIGRATION_PLAN.md)
- [VERIFICATION PLAN](VERIFICATION_PLAN.md)
- [BACKLOG](BACKLOG.md)
- [ACTION LOG](ACTION_LOG.md)

## Authority
[Approval](../../APPROVAL.md), [implementation status](../../IMPLEMENTATION_STATUS.md), [existing API](../../../api/openapi.yaml), [reference SQL](../../../backend/db/reference/001_schema.sql), [roadmap](../../ROADMAP.md), [ALR-01](../adaptive-learning-readiness.md). Earlier baseline assumes single owner; only a formally reviewed successor can replace it. The 29 approved tables, 71 operations, 59 FRs, 33 NFRs and existing backlog IDs remain intact. No code modified in this proposal.

## MUA-10 review documents (v0.2)
- [FR/NFR traceability](REQUIREMENTS_TRACEABILITY.md)
- [Threat model](THREAT_MODEL.md)
- [Decision register](DECISION_REGISTER.md)
- [M0 and benchmark evidence](M0_EVIDENCE_REVIEW.md)
- [Implementation sequence](IMPLEMENTATION_SEQUENCE.md)

Traceability and threat assessment recorded; MUA-10 approval remains open. The five M0 groups remain open.
