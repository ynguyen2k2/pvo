# Exposure-aware SRS / Memory Engine

Status: **PROPOSED / DEFERRED** (PVO v2). Recorded 2026-12-17. This document is not an approved implementation contract. No existing business rules, schema, API or UI approval is superseded.


Backlog: SRS-01–SRS-16, AN-11, AN-13–AN-14.

Evaluate FSRS as an established scheduling candidate rather than inventing a memory model. Selection, version, parameters, license and Go implementation suitability require research. The current frontend's Due queue (unreviewed or last Again/Hard) is illustrative, not an actual scheduling algorithm. Do not replace it in v1 as part of this archive.

## Memory vs intelligence
Memory Engine determines when a review is due based on qualifying recall outcomes. Learning Intelligence recommends what/how to practice using exposure, lookups, goals, context and relationships. Passive exposure or opening the answer must not be silently recorded as successful retrieval, postpone due dates or directly increase stability. Frequent lookups may indicate utility or recall difficulty, not proof of either.

Potential review unit: stable meaning ID plus retrieval direction/mode where justified; avoid both whole-item conflation and unnecessarily duplicating schedules. Decide whether recognition, listening and production require independent states; comparison/pattern exercises may reference multiple meanings and require explicit evidence attribution. Current six modes are Speaking, Listening, Meaning recall, Sentence completion, Pattern building and Compare usage. Writing is a future proposed activity, not an existing seventh mode. Preserve current eligibility rules.

## Records and states to evaluate
Append-only or auditable review history, meaning/review-unit ID, mode, rating, reveal/assistance context, timestamp, scheduler version and optional session link. Candidate states: difficulty, stability, estimated retrievability, due date, lapses, learning/relearning state. FSRS normally uses Again/Hard/Good/Easy; existing demo uses Again/Hard/Good plus Skipped. Decide mapping and whether to add Easy explicitly; Skipped is not a successful rating. Self-assessed ratings and model estimates are not verified proficiency or true observed retention. Define desired retention, overdue policy, relearning, initial/new cards, migration/replay and reproducibility.

## Integration gate
Approve scheduler interface and rules, compare algorithms on fixtures, validate deterministic scheduling and timezone semantics, handle edits/deletions/merges of meanings and duplicate reviews, test import/export compatibility. Keep scheduling separate from recommendations; due reviews should not be lost when recommendations or other filters change.
