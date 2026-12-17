# Learning Intelligence / Recommendation Engine

Status: **PROPOSED / DEFERRED** (PVO v2). Recorded 2026-12-17. This document is not an approved implementation contract. No existing business rules, schema, API or UI approval is superseded.


Backlog: INT-01–INT-17, HOME-22, AN-12–AN-14.

Use collected language and recorded interactions to propose useful next activities. Explain each suggestion and provide dismiss/adjust controls. Respect language, topic, mode eligibility, user goals, available time, review obligations and manual queue choices. Recommendations do not mutate Library membership, practice eligibility or memory schedule without an explicit approved rule.

| Signal | Proposed recommendation |
| --- | --- |
| High qualified exposure, low retrieval activity | Recall practice |
| Frequent lookups and repeated Again ratings | Meaning review |
| Stronger recall evidence, little production practice | Speaking or future writing |
| Low listening practice / reported difficulty | Listening |
| Similar meanings confused | Compare usage |
| Known vocabulary, difficulty constructing sentences | Pattern building |
| Long gap since review | Consider scheduled or discretionary review according to due state |
| Underexplored topic | Optional topic practice |
| Frequent exposure with no real-world usage | Optional production opportunity |

Do not infer comprehension, proficiency or difficulty solely from raw counts. Use minimum evidence, recency and clear provenance; tune thresholds and ranking after approval. Prevent repeated recommendation loops and avoid penalizing lack of tracking. Keep scheduled review obligations distinct from optional suggestions.

## Illustrative 30-minute plan (not a promised throughput)
10 scheduled reviews / 8 min; 5 listening activities / 5 min; 5 speaking / 8 min; 5 new knowledge / 6 min; 3 frequently looked-up / 3 min. Estimates only; avoid duplicate activities unless deliberately planned. Respect mode compatibility, actual time budget and user-edited target. Show reason, estimated duration and queue preview; support manual practice independently. Treat related meanings, patterns and comparisons as explicit graph relationships, not inferred expertise.

## Architecture
Read-only learning projections and SRS due states feed an explainable ranking/selection policy. Begin with deterministic rules if approved; do not require AI, embeddings or external services. Separate policy from scheduler, log policy version/reason, validate with fixture tests and later opt-in outcomes.
