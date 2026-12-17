# Learning time tracking

Status: **PROPOSED / DEFERRED** (PVO v2). Recorded 2026-12-17. This document is not an approved implementation contract. No existing business rules, schema, API or UI approval is superseded.


Backlog: TIME-01–TIME-12, HOME-01–HOME-09, HOME-15–HOME-17, AN-19–AN-20.

Distinguish journey duration (first qualifying study date to now), actual cumulative active study duration, today's minutes, active days, calendar-day average and active-day average. The existing demo has review timestamps, not active durations; never derive historical hours from timestamps or estimated seconds per exercise.

## Proposed session model
Capture start/end and active intervals, mode/language, optional item/meaning and source, recorded/manual provenance and timezone context. Pause, background state, inactivity, interrupted sessions and crash recovery must exclude unqualified time. Use monotonic elapsed measurements while active, UTC timestamps for persisted instants, and explicit timezone/day-boundary rules for reports. Do not double count overlapping activities or sessions; define multi-device reconciliation and offline retry. Session estimates remain estimates, separate from actual duration.

Manual logs may include watching TV, reading books, listening to podcasts and real-world conversation. Record user-entered minutes/date/language/activity separately from instrumented sessions; support correction, avoid duplicate overlap. No surveillance of external apps.

## Metrics and visualization
Daily/weekly time goal, separate meaning goal, total/weekly/monthly/cumulative minutes, seven-day bars, study-time heatmap, activity distribution, typical study hour, session timeline, per-language aggregates, current/longest streak (active-day definition to approve). Use actual active minutes or separately labeled attempts, never fabricated actual data. Empty and partial tracking states must be honest. Persist approved records only after model/privacy/API review.

## Test cases to specify
Pause/resume, background, inactivity, crash, timezone boundary, daylight-saving changes, duplicate events, overlapping sessions, manual edit/delete, no data and offline retries.
