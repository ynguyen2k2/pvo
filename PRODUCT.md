# PVO product context

## Platform
web

## Users
One knowledge owner, initially a Vietnamese learner of practical spoken English. Desktop for deeper organization; iPhone for quick capture and retrieval. The owner also performs local operator duties.

## Purpose
Personal linguistic knowledge management, not a course, flashcard app, or marketing site. Capture an expression quickly, enrich it later, distinguish meanings and usages, classify contexts with TMNRD and retrieve relevant expressions. Preserve source provenance and revisions. English first, multilingual-capable.

## Principles
- Make linguistic content the focal point; show structure without unnecessary decoration.
- Keep quick capture available and require only approved mandatory fields.
- Classification belongs to a meaning or usage, never the item globally. Distinguish Unspecified, Explicit and Inherited.
- Preview and confirm complex changes. Never represent a pending operation as committed; preserve drafts and show recovery guidance.
- Search evidence must belong to a compatible linguistic context; show matching context and explain empty states.
- Support keyboard, touch and narrow screens. No hover-only action or color-only meaning.

## Constraints
Approved SRS, 59 FRs (33 P0 / 26 P1), 33 NFRs, 71 API operations and physical design stay authoritative. Go/Chi/sqlc/pgx/Goose, PostgreSQL 18, React/TypeScript/Vite, Tailwind and shadcn/ui. No new AI, offline DB, graph, collaboration or learning features. No external runtime design service required. The prototype is simulated and not production software.

Proposed v0.11 workflow: collect several sentences quickly, save independent knowledge records and enrich later via a derived Inbox. Do not force completion during capture; no new lifecycle state. See Batch_Capture_Change.md.


## v0.12 — Batch language selection
One required shared language per batch, default English; each row retains that language through preview, duplicate resolution, save and resume. Match candidates only within the selected language. Display saved language in Inbox and item detail. Single capture shares the selector. Production uses stable language IDs from GET /catalog and existing capture request schemas; the approved seed currently contains only English. Japanese and Vietnamese are demo options, proposed additive catalog seeds before multilingual release, not yet approved or deployed. No database structure or API contract change for language selection. Mixed-language batches can be split into separate batches; no automatic detection.
