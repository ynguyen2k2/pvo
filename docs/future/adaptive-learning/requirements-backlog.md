# Canonical task backlog

Status: **PROPOSED / DEFERRED** (PVO v2). Recorded 2026-12-17. This document is not an approved implementation contract. No existing business rules, schema, API or UI approval is superseded.


The IDs below are preserved exactly from the conversation; no re-numbering. 130 total IDs (FE: 18, HOME: 24, TIME: 12, EXP: 12, ENGINE: 11, SRS: 16, INT: 17, AN: 20). FE entries are a historical conversation snapshot, not a fresh verification of merge state. All non-FE entries are proposals deferred to v2; ALR-01 is a separate proposed v1 readiness milestone.

## FE

| ID | Task |
| --- | --- |
| FE-01 | Home — new design proposed |
| FE-02 | Quick Capture — approved |
| FE-03 | Collection Studio — merged |
| FE-04 | Inbox / Linguistic Studio — merged |
| FE-05 | Expression Studio — merged |
| FE-06 | Library — implemented |
| FE-07 | Expression Details — merged |
| FE-08 | Pattern Studio — draft PR #11 |
| FE-09 | Comparison Studio — draft PR #12 |
| FE-10 | Topics & Collections — merged |
| FE-11 | Universal Search — implemented |
| FE-12 | Practice Desk — draft PR #13 |
| FE-13 | Practice Session — pending review |
| FE-14 | Knowledge Graph — pending review |
| FE-15 | Language Management — pending review |
| FE-16 | Settings — pending review |
| FE-17 | Import & Export — pending review |
| FE-18 | Mobile navigation — merged |

## HOME

| ID | Task |
| --- | --- |
| HOME-01 | Total learning time — lifetime hours |
| HOME-02 | Learning journey duration — days since first study |
| HOME-03 | Daily learning target — progress ring |
| HOME-04 | Weekly and monthly learning time — bar chart |
| HOME-05 | Cumulative learning time — line chart |
| HOME-06 | Learning consistency — activity heatmap |
| HOME-07 | Current and longest streak — statistics |
| HOME-08 | Daily average study time — metric |
| HOME-09 | Learning activity distribution — donut chart |
| HOME-10 | Knowledge growth — line chart |
| HOME-11 | Knowledge composition — stacked bar |
| HOME-12 | Practice performance — rating distribution |
| HOME-13 | Topic coverage — progress bars |
| HOME-14 | Multilingual progress — language cards |
| HOME-15 | Session history — timeline |
| HOME-16 | Learning source distribution — distribution chart |
| HOME-17 | Learning hours of the day — heatmap |
| HOME-18 | Knowledge funnel — funnel chart |
| HOME-19 | Learning milestones — timeline |
| HOME-20 | Frequently encountered expressions — ranked list |
| HOME-21 | Frequently searched expressions — ranked list |
| HOME-22 | Personalized recommendations — insight cards |
| HOME-23 | Customizable Home widgets — dashboard settings |
| HOME-24 | Overview / Learning / Knowledge tabs — adaptive navigation |

## TIME

| ID | Task |
| --- | --- |
| TIME-01 | Track active learning duration |
| TIME-02 | Record session start and end |
| TIME-03 | Exclude paused and inactive time |
| TIME-04 | Exclude background application time |
| TIME-05 | Track time by language |
| TIME-06 | Track time by practice mode |
| TIME-07 | Track time by knowledge item or meaning |
| TIME-08 | Support manual learning activity logging |
| TIME-09 | Support external learning activities |
| TIME-10 | Configure daily and weekly time goals |
| TIME-11 | Calculate historical learning statistics |
| TIME-12 | Persist learning session history |

## EXP

| ID | Task |
| --- | --- |
| EXP-01 | Knowledge added |
| EXP-02 | Qualified exposure |
| EXP-03 | Search impression |
| EXP-04 | Search lookup |
| EXP-05 | Detail view |
| EXP-06 | Meaning view |
| EXP-07 | Example exposure |
| EXP-08 | Audio playback |
| EXP-09 | Recall attempt |
| EXP-10 | Production attempt |
| EXP-11 | Real-world usage |
| EXP-12 | External exposure |

## ENGINE

| ID | Task |
| --- | --- |
| ENGINE-01 | Detect actual on-screen visibility |
| ENGINE-02 | Apply minimum visibility percentage |
| ENGINE-03 | Apply minimum exposure duration |
| ENGINE-04 | Detect foreground and background state |
| ENGINE-05 | Prevent duplicate exposure events |
| ENGINE-06 | Track exposure sources |
| ENGINE-07 | Calculate first seen and last seen |
| ENGINE-08 | Calculate distinct exposure days |
| ENGINE-09 | Aggregate item-level exposure history |
| ENGINE-10 | Aggregate meaning-level exposure history |
| ENGINE-11 | Define privacy and tracking controls |

## SRS

| ID | Task |
| --- | --- |
| SRS-01 | Research and select scheduling algorithm |
| SRS-02 | Define reviewable learning units |
| SRS-03 | Define meaning-level memory states |
| SRS-04 | Define practice-mode-specific memory states |
| SRS-05 | Record complete review history |
| SRS-06 | Calculate memory stability |
| SRS-07 | Calculate memory difficulty |
| SRS-08 | Calculate estimated retrievability |
| SRS-09 | Calculate next review date |
| SRS-10 | Define rating behavior |
| SRS-11 | Define relearning behavior |
| SRS-12 | Generate daily scheduled review queue |
| SRS-13 | Configure desired retention |
| SRS-14 | Handle overdue reviews |
| SRS-15 | Integrate scheduling with Practice Desk |
| SRS-16 | Support scheduling history and statistics |

## INT

| ID | Task |
| --- | --- |
| INT-01 | Detect high exposure but low practice |
| INT-02 | Detect frequently searched meanings |
| INT-03 | Detect meanings with repeated Again ratings |
| INT-04 | Detect knowledge not revisited recently |
| INT-05 | Detect insufficient listening practice |
| INT-06 | Detect insufficient speaking practice |
| INT-07 | Detect insufficient writing practice |
| INT-08 | Identify production opportunities |
| INT-09 | Recommend related meanings |
| INT-10 | Recommend comparison practice |
| INT-11 | Recommend grammar pattern practice |
| INT-12 | Recommend underexplored topics |
| INT-13 | Generate personalized daily learning plans |
| INT-14 | Balance new knowledge and scheduled reviews |
| INT-15 | Respect daily learning time budget |
| INT-16 | Explain recommendation reasons |
| INT-17 | Allow users to control recommendations |

## AN

| ID | Task |
| --- | --- |
| AN-01 | Home — overall learning analytics |
| AN-02 | Library — sort by exposure frequency |
| AN-03 | Library — sort by search frequency |
| AN-04 | Library — sort by last accessed |
| AN-05 | Library — sort by practice frequency |
| AN-06 | Library — filter by learning history |
| AN-07 | Expression Details — complete learning profile |
| AN-08 | Expression Details — exposure history chart |
| AN-09 | Expression Details — practice rating history |
| AN-10 | Expression Details — interaction timeline |
| AN-11 | Expression Details — SRS memory status |
| AN-12 | Expression Details — suggested next activity |
| AN-13 | Practice Desk — intelligent recommendations |
| AN-14 | Practice Desk — personalized session planning |
| AN-15 | Topics — topic learning coverage |
| AN-16 | Knowledge Graph — node size by exposure |
| AN-17 | Knowledge Graph — node size by practice frequency |
| AN-18 | Analytics — exposure versus practice map |
| AN-19 | Analytics — learning activity distribution |
| AN-20 | Analytics — per-language learning history |

## Existing frontend follow-up (historical discussion)
- Verify and merge PRs #11 (Pattern), #12 (Comparison), #13 (Practice Desk), in dependency order after browser checks and approval.
- Review Practice Session, Knowledge Graph, Settings, Language Management, Import & Export; design Inbox audio/media preview.
- Full regression, desktop/tablet/mobile and physical iPhone checks; frontend/backend integration.
- Practice Desk approved Draft A: single responsive layout; six mode grid; Due/New/All; icon selection; More import/export; all TMNRD filters; compact daily progress. Preserve custom target, preview, strict plan validation, eligibility and selection semantics. Browser verification outstanding in the discussion.
- Do not conflate these current v1 tasks with v2 proposals. See [roadmap](../../ROADMAP.md).

## Requirements revision checklist (before v2)
Product vision/scope; business, functional and non-functional requirements; learning use cases; domain model, interaction event, memory and session models; conceptual, logical and physical DB design; architecture; backward-compatible API contracts; UI/UX; acceptance/testing; implementation roadmap. All require review of the existing authoritative specifications.
