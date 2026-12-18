# PVO project roadmap — supplemental planning record

Status: created 2026-12-17 to preserve the current conversation's decisions. The authoritative approved local/backend roadmap was not present in the inspected GitHub main branch. Reconcile this supplemental record with it; do not treat this as replacement or evidence of completed work.

## Multi-user architecture track (proposed successor baseline)

Option B — personal accounts with sharing — selected. The [multi-user design package](architecture/multi-user/README.md) records proposed architecture and the [MU/MUA backlog](architecture/multi-user/BACKLOG.md). MUA-01 source assessment recorded; MUA-02–09 drafts documented; MUA-10 [FR/NFR traceability](architecture/multi-user/REQUIREMENTS_TRACEABILITY.md) and threat review recorded; successor baseline/contract/physical design and approval gate remain open. Prioritize ownership and private-account isolation review before enabling remaining knowledge APIs; preserve the original M0 groups, approved schema and API until reviewed successor approval. Sharing follows private isolation, then integration and security tests. ALR-01 and adaptive learning remain deferred/readiness only.

## Active PVO v1
1. Complete existing frontend reviews and verification. Historical snapshot: Pattern Studio PR #11, Comparison Studio PR #12 and Practice Desk PR #13 were draft and stacked; verify live status and dependency order before action. Review Practice Session, Graph, Settings, Language Management, Import/Export, Inbox audio/media preview and remaining UI. Validate desktop/tablet/mobile, real iPhone and full regression before merging.
2. **ALR-01 — Adaptive Learning Readiness**: proposed architecture review before finalizing backend; [checklist and acceptance gate](architecture/adaptive-learning-readiness.md). No v2 implementation.
3. Complete v1 backend in accordance with approved requirements, Go/Chi/sqlc/pgx/Goose direction and OpenAPI v1.1. Verify actual implementation milestone in authoritative repo/local docs before resuming.
4. Integrate frontend/backend, run functional and contract tests, release stable v1.

## Deferred PVO v2 — Adaptive Language Learning
Only after explicit approval and requirements/design gates:
1. Review and approve product, requirements, domain model, database and API changes.
2. Implement approved exposure and time/session tracking with privacy and reliability controls.
3. Implement chosen SRS memory engine and review history.
4. Implement explainable learning intelligence and personalized practice.
5. Implement approved Home v2 and analytics, Library/Details/Topics/Graph integrations and adaptive Practice Desk.
6. Full integration, validation, migration and release checks.

No date or commitment is assumed. [Canonical backlog](future/adaptive-learning/requirements-backlog.md) preserves all original IDs; [proposal index](future/adaptive-learning/README.md) holds detailed discussion. Prioritize current v1 work; defer v2 until explicitly activated.
