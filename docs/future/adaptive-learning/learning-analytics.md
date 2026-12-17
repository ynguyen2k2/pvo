# Learning analytics and evidence semantics

Status: **PROPOSED / DEFERRED** (PVO v2). Recorded 2026-12-17. This document is not an approved implementation contract. No existing business rules, schema, API or UI approval is superseded.


Backlog: AN-01–AN-20, HOME-01–HOME-24.

Aggregate global, language, topic, knowledge item, meaning and event levels. Apply explicit period/timezone, filters and counting units. Topics may overlap; do not imply mutually exclusive shares. Preserve item vs meaning distinctions and keep patterns/comparisons/relationships separate from item counts.

| Metric | Definition / constraint |
| --- | --- |
| Knowledge counts/composition | Current items by type/language; meanings counted separately |
| Growth | Historical creation/processing events if available; current inventory alone cannot reconstruct history |
| Topic coverage | Distinct practiced meanings / available meanings in that topic, period and mode clearly indicated |
| Review performance | Good/Hard/Again share of rated attempts; Skipped separate; not true retention |
| Practice distribution | Actual active minutes if recorded, otherwise attempt count explicitly labeled |
| Search frequency | Intentional lookup events, not raw search results |
| Exposure frequency | Qualified opportunities to see, not confirmed reading |
| Last accessed | Latest qualifying interaction under published definition |
| Exposure/practice map | Counts on independent axes for a chosen period |
| Actual duration/streak/history | Require reliable time/session tracking and persistence |
| Memory estimate | Model-based, versioned; distinguish from observed recall |
| Proficiency | Requires separate validated assessment; do not infer from activity |

## Workspace integration
Home: analytics summary and insights. Library: counts, sorting and filters. Details: history, rating trend, source distribution, memory status and next activity. Practice Desk: scheduled queue and recommendation lane. Topics: coverage. Graph: opt-in node size by frequency with legend. Show zero only when tracked evidence is truly zero, otherwise unavailable/partial. Avoid misleading cumulative charts mixing captures, processed items and practiced meanings as if same units; separate series and label denominators. Provide accessible textual equivalents, period selectors and empty states. No fake data in production.

## Current feasibility
Frontend fixture knowledge counts, language/type distribution, linked topics, review timestamps and rated attempts can support prototype calculations. Actual study time, time goals, durable history, external activities, exposure/search logging, scheduling and proficiency require new approved models. The approved Practice Desk draft counts unique non-skipped meanings reviewed today in demo memory; its daily progress is not a persistent history.
