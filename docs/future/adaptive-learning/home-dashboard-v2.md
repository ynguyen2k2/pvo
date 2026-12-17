# Home Dashboard v2 — visual design archive

Status: **PROPOSED / DEFERRED** (PVO v2). Recorded 2026-12-17. This document is not an approved implementation contract. No existing business rules, schema, API or UI approval is superseded.


The current frontend Home has spotlight, practice target, Inbox/Library/capture shortcuts, recent knowledge and language distribution. Preserve quick access and Quiet Intelligence. Preferred **Draft D** was recommended, not approved; do not replace the approved v1 Home.

## Reference patterns discussed
LingQ-style study time and vocabulary growth; Anki-style review/rating history; Duolingo-style meaningful learning rather than raw app uptime; LangTrack-style timer and activity calendar; GitHub-like heatmap. These are conceptual inspiration references from discussion, not independently verified current product specifications.

## Four visual directions
| Draft | Layout and purpose |
| --- | --- |
| A — Daily focus | Daily goal ring and continue learning at top, quick actions, recent knowledge; fast start |
| B — Learning analytics | Lifetime hours, journey and active days, weekly/monthly trend, activity heatmap; long-term habits |
| C — Knowledge intelligence | Knowledge total and growth line, composition, topics, patterns/comparisons/connections; personal database |
| D — Balanced dashboard | Daily goal and action, compact time/knowledge metrics, weekly trend, quick access; details in tabs |

## Draft D wireframe (conceptual)
```text
HOME              [language filter] [settings]
[ Overview | Learning | Knowledge ]
[ Daily time goal + meanings practiced ] [Continue]
[ Total study time ] [ Knowledge items ]
[ Active days      ] [ Due meanings    ]
[ This week: study time bars           ]
[ Inbox ] [ Library ] [ Capture ]
[ Suggested next activity / recent knowledge ]
```
Desktop: grid/bento with two or more columns when space allows; mobile: stacked, compact, no horizontal overflow or altered stable bottom navigation. Overview prioritizes action, Learning shows time/consistency/practice history, Knowledge shows growth/composition/topics/relationships. Widget customization is proposed.

## Visual inventory
| Visual | Data / interpretation |
| --- | --- |
| Lifetime study hours, elapsed journey, daily average, daily goal ring | Active duration vs elapsed history; separate time/meaning targets |
| Weekly/monthly/year time bars, cumulative time line | Time investment; date ranges and units |
| Activity heatmap and calendar | Active minutes per day; streak/active days; date labels and legend |
| Study distribution donut/stacked bar | Six modes or manual learning activities; attempts only if labeled as such |
| Knowledge growth line | Captured/processed/practiced trends with distinct units |
| Knowledge composition stacked bar | Vocabulary, collocations, sentences, expressions; separate patterns/comparisons/links |
| Review performance stacked ratings and trend | Good/Hard/Again; Skipped separate; not retention |
| Topic coverage bars/treemap | Practiced/available meanings; overlapping memberships |
| Language cards | Separate time, item counts and goals by language |
| Milestone/session timeline, learning funnel | Historical events; funnel cohorts need definitions |
| Source distribution, learning hour-of-day chart | TV/books/podcasts/manual logs vs in-app workspace sources |
| Mode coverage and TMNRD distribution | Activity or taxonomy coverage, not ability |
| Frequently seen/looked up lists, exposure/practice scatter, insights | Explainable next activities |
| Graph growth, weekly comparison, difficulty distribution | Connections, changes and rated difficulty |

Earlier examples (128h 35m, 186-day journey, 24/30 minutes, 1,248 items, 86 exposures, etc.) were fictional visual placeholders. No such values may be inferred for the user. Use real measured data after tracking approval. For currently untracked measures show empty/unavailable states. Reference [canonical backlog](requirements-backlog.md) HOME-01–HOME-24, [analytics](learning-analytics.md) and [time tracking](learning-time-tracking.md).
