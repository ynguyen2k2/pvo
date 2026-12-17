# Adaptive Learning — proposal archive

Status: **PROPOSED / DEFERRED** (PVO v2). Recorded 2026-12-17. This document is not an approved implementation contract. No existing business rules, schema, API or UI approval is superseded.


## Decision and scope
Finish PVO v1 first. Adaptive learning implementation is deferred by the user on 2026-12-17; prepare the backend for extension without prematurely implementing v2. The approved current PVO contracts take precedence. PVO remains a multilingual knowledge organizer for expressions, sentences, vocabulary, collocations, meanings, patterns, comparisons and TMNRD classification. The intended future evolution is an adaptive language knowledge and learning system.

## Reading order
- [Product vision](product-vision.md)
- [Canonical requirements backlog](requirements-backlog.md) — 130 original task IDs, including the historical FE status snapshot.
- [Exposure and interaction tracking](exposure-tracking.md)
- [Learning time tracking](learning-time-tracking.md)
- [SRS integration](srs-integration.md)
- [Recommendation engine](recommendation-engine.md)
- [Learning analytics](learning-analytics.md)
- [Home Dashboard v2](home-dashboard-v2.md)
- [Open decisions](open-decisions.md)
- [ALR-01 architecture readiness](../../architecture/adaptive-learning-readiness.md)
- [Project roadmap](../../ROADMAP.md)

## Evidence boundaries
The discussion inspected a frontend-only mockup with in-memory fixtures and review records containing meaning ID, mode, rating, response and timestamp. It does not establish actual study duration, real-world encounters, persistent personal learning history or validated proficiency. Existing due-review logic is illustrative, not FSRS. All sample numbers in prior UI drafts are fictional. No data migrations, new endpoints, frontend edits or adaptive algorithms are authorized by this archive. The local/backend authoritative specifications were not present on the inspected GitHub main branch; reconcile with them before implementation.

## Activation gate
Explicit product approval, verified current backend specifications, agreed event and privacy rules, approved requirements and domain/database/API changes, UI review, tests and rollout plan. Keep IDs stable; update status and link decision records rather than silently renumbering or replacing requirements.
