# ALR-01 — Adaptive Learning Readiness

Status: **PROPOSED v1 architecture-readiness milestone; implementation not authorized by this documentation PR.** Recorded 2026-12-17.

## Objective
Design current backend boundaries to make later adaptive learning feasible without rebuilding core knowledge management. User explicitly deferred adaptive learning implementation. The intended stack from project discussions is Go, Chi, sqlc, pgx, Goose and PostgreSQL; current backend source and approved documents were not present on inspected GitHub main. Treat suggested package names and event contracts as proposals, not verified implementation.

## Candidate architecture
Modular monolith: knowledge, capture, organization, practice, relationship, identity/settings, platform and transport, with a narrow extension boundary for events. Later modules: exposure, memory (SRS), intelligence and analytics. Core owns stable knowledge/meaning identifiers and invariants; learning modules reference them without owning or mutating core semantics. A replaceable scheduling port and recommendation policy boundary may be justified by actual requirements; do not add speculative abstractions or empty modules now.

```text
Frontend -> REST / Chi -> Core application modules -> PostgreSQL
                             |
                       approved extension boundary
                             |
                  future Exposure / Memory / Intelligence / Analytics
```

## Readiness checklist
- [ ] Review existing backend module boundaries against approved architecture.
- [ ] Review approved domain and database models.
- [ ] Verify stable knowledge and meaning IDs, ownership, lifecycle.
- [ ] Define candidate domain event contracts and versioning.
- [ ] Evaluate reliable delivery and idempotency where needed.
- [ ] Review practice/review/session history models; distinguish timestamp from duration.
- [ ] Define or document scheduling extension interface only if justified.
- [ ] Define or document recommendation extension interface only if justified.
- [ ] Establish additive/backward-compatible API evolution rules.
- [ ] Document future adaptive learning boundaries and deferred scope.
- [ ] Define architecture acceptance tests and migration/compatibility checks.

## Candidate event boundary
Examples: knowledge.created, meaning.accessed (telemetry subject to privacy approval), practice.review.completed, session.completed. Version, event ID, occurrence time, relevant stable IDs, authenticated scope where applicable. For example a practice.review.completed candidate payload has schemaVersion, eventId, userId (if the existing identity model provides it), meaningId, sessionId, practiceMode, rating and occurredAt. No endpoint or event schema is approved by this example. Keep domain facts distinct from client visibility telemetry and self-reported external activity. Consider a transactional outbox only for approved durable events needing atomicity and retry; no Kafka/RabbitMQ or microservices by default. Prefer simple in-process boundaries until reliability requirements justify otherwise.

## Acceptance gate
Compare against authoritative AGENTS/PRODUCT/DESIGN/IMPLEMENTATION_STATUS, approved business rules, FR/NFR, use cases, domain and DB models, architecture and OpenAPI v1.1. Produce gap analysis and a minimal approved readiness decision record. Verify existing API/contracts/invariants and tests unchanged; any schema or API evolution needs separate approval. No adaptive scheduling, instrumentation, new learning tables, data migrations or production code in this PR. If historical data collection is desired before v2, approve that limited scope and privacy policy explicitly; do not assume it is authorized by readiness.

References: [future proposal archive](../future/adaptive-learning/README.md), [roadmap](../ROADMAP.md).
