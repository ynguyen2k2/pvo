# Knowledge exposure and interaction tracking

Status: **PROPOSED / DEFERRED** (PVO v2). Recorded 2026-12-17. This document is not an approved implementation contract. No existing business rules, schema, API or UI approval is superseded.


Backlog: EXP-01–EXP-12, ENGINE-01–ENGINE-11, AN-02–AN-10, AN-16, HOME-20–HOME-21.

## Event definitions
Record knowledge-added as the beginning of history, not an exposure by itself. Qualified exposure is a measurable opportunity to see text; search impression is a qualified visible search result; search lookup is intentional opening from a search context. A detail view is an intentional open from any page; a meaning view/example exposure identifies the relevant subobject when available. Audio playback, recall attempt, production attempt, real-world usage and external exposure are distinct. Manual real-world/external records carry provenance; no automatic claim of correct use. Avoid treating all detail views as evidence of recognition.
 
Proposed frontend heuristic: IntersectionObserver on the text region, at least 75% visible continuously for 2 seconds while document is foreground/visible; reset on loss of qualification. An off-screen result, quick scroll, hidden tab, render or refresh alone is not an exposure. Intentional detail open can record a detail view and count an exposure only when its exposure rule is satisfied (avoid double counting). Re-entry after a deliberate separation may qualify again. Final thresholds, observation window and deduplication are open decisions. Actual reading/attention cannot be inferred from visibility alone.

## Deduplication and identity
Use stable item IDs, optional meaning ID (never guess a meaning from a surface form), event ID/idempotency key, occurrence time, source workspace, schema version and user scope if relevant. Distinguish surface encounter from intentional lookup, impressions vs opens. Deduplicate duplicate UI render, refresh, retry and repeated visibility in the same encounter; define cross-tab/device and session policy. No raw typed search query collection by default; avoid sensitive response/audio payloads. Confirm privacy controls, deletion, retention and access rules before instrumentation.

Illustrative event only (not an API contract):
```json
{"eventId":"event-uuid","schemaVersion":1,"itemId":"expression-001","meaningId":"meaning-001","eventType":"SEARCH_LOOKUP","source":"library","occurredAt":"2026-12-17T03:30:00Z"}
```

## Projections
Lifetime since added, first/last seen, distinct exposure dates, counts by source (Home, Library, Universal Search, Practice, Graph, other), search lookups, views, active recall/production, last practiced. For item-level totals, count distinct events; do not sum child meaning counts when the same encounter appears across meanings. Separate total exposure from lookup and practice denominators; counts can overlap. Show evidence provenance and tracking start date; absent historic records mean unavailable, not necessarily zero.

## UI examples
Library row: eye count, lookup count, practice count, optional last seen; sort/filter by counts/recency. Details: learning history, activity timeline, exposure by week/source, review distribution, suggested next activity. Home: frequently encountered/looked up, worth revisiting; Topics: practiced/exposed coverage; Graph: optional node-size encoding with legend. Exposure vs practice scatterplot distinguishes mostly passive exposure from active practice; axes are counts for a selected interval, not ability. E.g. 86 opportunities to see, 12 lookups and 18 reviews are separate hypothetical measures. External movie/book/work encounters may be manually logged later; no external monitoring assumed.
