# UX screen-to-API traceability v0.9

Generated from approved OpenAPI v1.0; screen allocations are proposed. Shared plan/status screens apply to all relevant workflows. The prototype implements only the subset documented in UI_UX_Design.md.

| Operation ID | Method | Path (relative to /api/v1) | Phase | UI surface | Direct FR references |
|---|---|---|---|---|---|
| login | POST | /auth/login | P0 | UX-S01 | FR-055 |
| getSession | GET | /auth/session | P0 | UX-S01 | FR-055 |
| logout | POST | /auth/logout | P0 | UX-S01 | FR-055 |
| reauthenticate | POST | /auth/reauth | P1 | UX-S01 | FR-036, FR-054, FR-055 |
| getCatalog | GET | /catalog | P0 | UX-S07, UX-S08 | FR-004, FR-015 |
| previewCapture | POST | /capture/previews | P0 | UX-S03, UX-S04 | FR-005, FR-006, FR-025, FR-026, FR-059 |
| commitCapture | POST | /capture/commits | P0 | UX-S03, UX-S04 | FR-001, FR-003, FR-004, FR-005, FR-006, FR-007, FR-009, FR-010, FR-020, FR-021, FR-025, FR-026, FR-037, FR-056, FR-057, FR-059 |
| getItem | GET | /items/{id} | P0 | UX-S05, UX-S06 | FR-002, FR-008, FR-009, FR-010, FR-014, FR-019, FR-021 |
| updateItem | PATCH | /items/{id} | P0 | UX-S05, UX-S06 | FR-003, FR-004, FR-037, FR-056, FR-057 |
| replaceForms | PUT | /items/{id}/forms | P0 | UX-S05, UX-S06 | FR-005, FR-006, FR-007, FR-037, FR-056, FR-057 |
| listForms | GET | /items/{id}/forms | P0 | UX-S05, UX-S06 | FR-002, FR-007 |
| createMeaning | POST | /items/{id}/meanings | P0 | UX-S06 | FR-009, FR-037, FR-056, FR-057 |
| listMeanings | GET | /items/{id}/meanings | P0 | UX-S06 | FR-002, FR-009 |
| updateMeaning | PATCH | /meanings/{id} | P0 | UX-S06 | FR-009, FR-037, FR-056, FR-057 |
| createUsage | POST | /meanings/{id}/usages | P0 | UX-S06 | FR-010, FR-037, FR-056, FR-057 |
| listUsages | GET | /meanings/{id}/usages | P0 | UX-S06 | FR-002, FR-010 |
| updateUsage | PATCH | /usages/{id} | P0 | UX-S06 | FR-010, FR-037, FR-056, FR-057 |
| getClassifications | GET | /contexts/{id}/classifications | P0 | UX-S07 | FR-012, FR-013, FR-014 |
| setClassification | PUT | /contexts/{id}/classifications/{dimension} | P0 | UX-S07 | FR-012, FR-013, FR-014, FR-037, FR-056, FR-057 |
| createValue | POST | /classification-values | P0 | UX-S08 | FR-015, FR-037, FR-056, FR-057 |
| updateValue | PATCH | /classification-values/{id} | P0 | UX-S08 | FR-015, FR-016, FR-037, FR-056, FR-057 |
| previewVocabularyChange | POST | /vocabulary/plans | P0 | UX-S08 | FR-016, FR-059 |
| commitVocabularyChange | POST | /vocabulary/commits | P0 | UX-S08 | FR-016, FR-037, FR-056, FR-057, FR-059 |
| createRelationship | POST | /relationships | P0 | UX-S09 | FR-017, FR-037, FR-056, FR-057 |
| updateRelationship | PATCH | /relationships/{id} | P0 | UX-S09 | FR-018, FR-037, FR-056, FR-057 |
| unlinkRelationship | DELETE | /relationships/{id} | P0 | UX-S09 | FR-018, FR-021, FR-037, FR-056, FR-057 |
| listRelationships | GET | /nodes/{id}/relationships | P0 | UX-S09 | FR-019 |
| previewExample | POST | /nodes/{id}/example-previews | P0 | UX-S09 | FR-020, FR-021 |
| commitExample | POST | /nodes/{id}/example-commits | P0 | UX-S09 | FR-020, FR-021, FR-037, FR-056, FR-057 |
| createFragment | POST | /contexts/{id}/fragments | P0 | UX-S09 | FR-021, FR-037, FR-056, FR-057 |
| listFragments | GET | /contexts/{id}/fragments | P0 | UX-S09 | FR-021 |
| updateFragment | PATCH | /fragments/{id} | P0 | UX-S09 | FR-021, FR-037, FR-056, FR-057 |
| removeFragment | DELETE | /fragments/{id} | P0 | UX-S09 | FR-021, FR-037, FR-056, FR-057 |
| searchKnowledge | POST | /search | P0 | UX-S02 | FR-008, FR-028, FR-029, FR-030, FR-031, FR-058 |
| getOperation | GET | /operations/{id} | P0 | UX-S10 | FR-056, FR-057, FR-059 |
| getReceipt | GET | /receipts/{key} | P0 | UX-S10 | FR-056, FR-057 |
| previewLifecycle | POST | /lifecycle/plans | P1 | UX-S13 | FR-011, FR-033, FR-034, FR-036 |
| commitLifecycle | POST | /lifecycle/commits | P1 | UX-S13 | FR-011, FR-033, FR-034, FR-036, FR-037, FR-056, FR-057, FR-059 |
| resolveIdentity | GET | /identity/{id}/resolution | P1 | UX-S13 | FR-035 |
| searchRecovery | POST | /recovery/search | P1 | UX-S13 | FR-032 |
| listRevisions | GET | /subjects/{id}/revisions | P1 | UX-S14 | FR-038 |
| getRevision | GET | /revisions/{id} | P1 | UX-S14 | FR-038 |
| compareRevisions | POST | /revision-comparisons | P1 | UX-S14 | FR-039 |
| previewRevisionRestore | POST | /revision-restores/plans | P1 | UX-S14 | FR-040 |
| commitRevisionRestore | POST | /revision-restores/commits | P1 | UX-S14 | FR-037, FR-040, FR-056, FR-057 |
| getChangeSet | GET | /change-sets/{id} | P1 | UX-S14 | FR-041 |
| previewPromotion | POST | /fragment-promotions/plans | P1 | UX-S12 | FR-022 |
| commitPromotion | POST | /fragment-promotions/commits | P1 | UX-S12 | FR-022, FR-037, FR-056, FR-057 |
| listSources | GET | /sources | P1 | UX-S11 | FR-023 |
| createSource | POST | /sources | P1 | UX-S11 | FR-023, FR-037, FR-056, FR-057 |
| updateSource | PATCH | /sources/{id} | P1 | UX-S11 | FR-023, FR-037, FR-056, FR-057 |
| createOccurrence | POST | /sources/{id}/occurrences | P1 | UX-S11 | FR-023, FR-037, FR-056, FR-057 |
| listOccurrences | GET | /sources/{id}/occurrences | P1 | UX-S11 | FR-023 |
| updateOccurrence | PATCH | /occurrences/{id} | P1 | UX-S11 | FR-023, FR-037, FR-056, FR-057 |
| createMediaReference | POST | /media-references | P1 | UX-S11 | FR-024, FR-037, FR-056, FR-057 |
| listMediaReferences | GET | /media-references | P1 | UX-S11 | FR-024 |
| updateMediaReference | PATCH | /media-references/{id} | P1 | UX-S11 | FR-024, FR-037, FR-056, FR-057 |
| previewExtraction | POST | /extractions/plans | P1 | UX-S12 | FR-027 |
| commitExtraction | POST | /extractions/commits | P1 | UX-S12 | FR-027, FR-037, FR-056, FR-057 |
| previewMerge | POST | /merges/plans | P1 | UX-S15 | FR-042, FR-043, FR-044, FR-045 |
| commitMerge | POST | /merges/commits | P1 | UX-S15 | FR-037, FR-046, FR-056, FR-057, FR-059 |
| stageImport | POST | /imports/uploads | P1 | UX-S16 | FR-047, FR-051 |
| previewImport | POST | /imports/plans | P1 | UX-S16 | FR-047, FR-048, FR-051, FR-059 |
| commitImport | POST | /imports/commits | P1 | UX-S16 | FR-037, FR-049, FR-051, FR-056, FR-057, FR-059 |
| prepareExport | POST | /exports | P1 | UX-S17 | FR-050, FR-052, FR-059 |
| downloadExport | GET | /exports/{id}/download | P1 | UX-S17 | FR-050, FR-052 |
| discardPlan | DELETE | /plans/{id} | P0 | UX-S10 | FR-025, FR-026, FR-042, FR-048 |
| getPlan | GET | /plans/{id} | P0 | UX-S10 | FR-006, FR-025, FR-026, FR-048, FR-059 |
| cancelOperation | POST | /operations/{id}/cancel | P1 | UX-S10 | FR-048, FR-059 |
| listCaptures | GET | /items/{id}/captures | P0 | UX-S05, UX-S06 | FR-005, FR-028 |
| getExport | GET | /exports/{id} | P1 | UX-S17 | FR-050, FR-052 |

Operator UX-S18: FR-053 backup create/verify (P0); FR-054 restore plan/commit/verify (P1); FR-055 owner create/reset; FR-058 retrieval audit/rebuild. These are CLI, not HTTP. 71/71 operations and 59/59 FR identifiers mapped; identifier coverage only.

### v0.11 proposed refinement
Batch capture: FR-025, FR-026, FR-005/006, FR-037, FR-056/057/059; reuse existing capture previews/commits, receipt and status contracts. Inbox: FR-028/030/031 with proposed additive missing-meaning predicate on POST /search, GET /items/{id}, existing meaning editor. Full server-side pagination and runtime tests pending. No FR priority change.


## v0.12 — Batch language selection
One required shared language per batch, default English; each row retains that language through preview, duplicate resolution, save and resume. Match candidates only within the selected language. Display saved language in Inbox and item detail. Single capture shares the selector. Production uses stable language IDs from GET /catalog and existing capture request schemas; the approved seed currently contains only English. Japanese and Vietnamese are demo options, proposed additive catalog seeds before multilingual release, not yet approved or deployed. No database structure or API contract change for language selection. Mixed-language batches can be split into separate batches; no automatic detection.
