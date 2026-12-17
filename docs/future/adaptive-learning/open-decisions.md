# Open decisions and activation gates

Status: **PROPOSED / DEFERRED** (PVO v2). Recorded 2026-12-17. This document is not an approved implementation contract. No existing business rules, schema, API or UI approval is superseded.


All items here remain unresolved unless explicitly approved later. The user deferred adaptive learning and requested architecture readiness, not implementation.

| Area | Decision required |
| --- | --- |
| Scope | Which proposed IDs enter initial v2 release; approval and acceptance criteria |
| Identity | Item/meaning/review-unit granularity, changes/deletes/merges, mode and direction |
| Events | Taxonomy, schema version, provenance, transaction boundaries, idempotency and ordering |
| Exposure | Text region, 75%/2s thresholds, dedup window, repeated encounters, detail open vs visibility, foreground |
| Privacy | Opt-in/opt-out, purpose, access, retention, deletion, export, no raw search text by default |
| Time | Active/idle policy, pause, crash, background, overlap, timezone, manual log and goals |
| Memory | FSRS vs alternatives, library/version/license, rating mapping including Easy/Skipped, review-unit state, desired retention |
| Recommendations | Eligibility, thresholds, ranking, evidence sufficiency, due vs discretionary, dismiss/control |
| Analytics | Denominators, historical availability, timezones, topic overlap, accessibility, no proficiency inference |
| UI | Home Draft A/B/C/D, widget selection, mobile actions, exposure counters and filters |
| Persistence | Migrations, ownership, replay, offline, concurrency, versioning and backward compatibility |
| Delivery | Whether transactional outbox is justified; avoid premature queue infrastructure |
| Integration | Reconcile local authoritative docs, test plan, migration and rollout gates |

Before implementation, revisit product vision, business rules, functional/non-functional requirements, use cases, domain model, event/memory/session models, conceptual/logical/physical DB designs, architecture and API contracts, UI/UX, acceptance criteria, roadmap. Preserve approved requirements until explicitly revised. Record decisions, date and approval source; reference original task IDs.
