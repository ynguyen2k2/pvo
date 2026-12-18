# API authorization impact and successor contract proposal

**Status: DESIGN PROPOSAL v0.1 — 2026-12-18.** Option B (personal accounts with sharing) selected by owner; subsequent detailed defaults are engineering proposals, not approval of a new schema, contract or implementation. Baseline: main 58731efe0e2323cac9d8194d8dc9d7055916f110. Preserve approved v1.1 and existing M0 gates until explicitly superseded.

All 71 approved v1.1 operations mapped below: 38 P0 and 33 P1, four currently enabled. Do not edit api/openapi.yaml or generated clients yet. Private routes retain their paths and derive principal from session; shared DTOs use separate endpoints. The existing Session.ownerId may remain compatibility field for account ID; review semantics, error and version policy before successor contract (version label not yet decided). Never accept arbitrary ownerId as authorization. Scope filters before ranking/paging, cursors bound to account + query, no-store responses, same-origin credentials and CSRF, expected revisions, preview/commit and receipt recovery retained.

| Operation | Method/path under /api/v1 | Phase | Availability | Authorization group |
| --- | --- | --- | --- | --- |
| login | POST /auth/login | P0 | Enabled | Session / credential |
| getSession | GET /auth/session | P0 | Enabled | Session / credential |
| logout | POST /auth/logout | P0 | Enabled | Session / credential |
| reauthenticate | POST /auth/reauth | P1 | Gated | Session / credential |
| getCatalog | GET /catalog | P0 | Gated | Catalog |
| previewCapture | POST /capture/previews | P0 | Gated | Capture |
| commitCapture | POST /capture/commits | P0 | Gated | Capture |
| getItem | GET /items/{id} | P0 | Gated | Item |
| updateItem | PATCH /items/{id} | P0 | Gated | Item |
| replaceForms | PUT /items/{id}/forms | P0 | Gated | Item |
| listForms | GET /items/{id}/forms | P0 | Gated | Item |
| createMeaning | POST /items/{id}/meanings | P0 | Gated | Item |
| listMeanings | GET /items/{id}/meanings | P0 | Gated | Item |
| updateMeaning | PATCH /meanings/{id} | P0 | Gated | Semantic context |
| createUsage | POST /meanings/{id}/usages | P0 | Gated | Semantic context |
| listUsages | GET /meanings/{id}/usages | P0 | Gated | Semantic context |
| updateUsage | PATCH /usages/{id} | P0 | Gated | Semantic context |
| getClassifications | GET /contexts/{id}/classifications | P0 | Gated | Classification |
| setClassification | PUT /contexts/{id}/classifications/{dimension} | P0 | Gated | Classification |
| createValue | POST /classification-values | P0 | Gated | Classification |
| updateValue | PATCH /classification-values/{id} | P0 | Gated | Classification |
| previewVocabularyChange | POST /vocabulary/plans | P0 | Gated | Classification |
| commitVocabularyChange | POST /vocabulary/commits | P0 | Gated | Classification |
| createRelationship | POST /relationships | P0 | Gated | Relationships |
| updateRelationship | PATCH /relationships/{id} | P0 | Gated | Relationships |
| unlinkRelationship | DELETE /relationships/{id} | P0 | Gated | Relationships |
| listRelationships | GET /nodes/{id}/relationships | P0 | Gated | Relationships |
| previewExample | POST /nodes/{id}/example-previews | P0 | Gated | Examples / fragments |
| commitExample | POST /nodes/{id}/example-commits | P0 | Gated | Examples / fragments |
| createFragment | POST /contexts/{id}/fragments | P0 | Gated | Examples / fragments |
| listFragments | GET /contexts/{id}/fragments | P0 | Gated | Examples / fragments |
| updateFragment | PATCH /fragments/{id} | P0 | Gated | Examples / fragments |
| removeFragment | DELETE /fragments/{id} | P0 | Gated | Examples / fragments |
| searchKnowledge | POST /search | P0 | Gated | Search |
| getOperation | GET /operations/{id} | P0 | Gated | Operations |
| getReceipt | GET /receipts/{key} | P0 | Enabled | Operations |
| previewLifecycle | POST /lifecycle/plans | P1 | Gated | Lifecycle / merge |
| commitLifecycle | POST /lifecycle/commits | P1 | Gated | Lifecycle / merge |
| resolveIdentity | GET /identity/{id}/resolution | P1 | Gated | Lifecycle / merge |
| searchRecovery | POST /recovery/search | P1 | Gated | Search |
| listRevisions | GET /subjects/{id}/revisions | P1 | Gated | History |
| getRevision | GET /revisions/{id} | P1 | Gated | History |
| compareRevisions | POST /revision-comparisons | P1 | Gated | History |
| previewRevisionRestore | POST /revision-restores/plans | P1 | Gated | History |
| commitRevisionRestore | POST /revision-restores/commits | P1 | Gated | History |
| getChangeSet | GET /change-sets/{id} | P1 | Gated | History |
| previewPromotion | POST /fragment-promotions/plans | P1 | Gated | Examples / fragments |
| commitPromotion | POST /fragment-promotions/commits | P1 | Gated | Examples / fragments |
| listSources | GET /sources | P1 | Gated | Sources / extraction |
| createSource | POST /sources | P1 | Gated | Sources / extraction |
| updateSource | PATCH /sources/{id} | P1 | Gated | Sources / extraction |
| createOccurrence | POST /sources/{id}/occurrences | P1 | Gated | Sources / extraction |
| listOccurrences | GET /sources/{id}/occurrences | P1 | Gated | Sources / extraction |
| updateOccurrence | PATCH /occurrences/{id} | P1 | Gated | Sources / extraction |
| createMediaReference | POST /media-references | P1 | Gated | Sources / extraction |
| listMediaReferences | GET /media-references | P1 | Gated | Sources / extraction |
| updateMediaReference | PATCH /media-references/{id} | P1 | Gated | Sources / extraction |
| previewExtraction | POST /extractions/plans | P1 | Gated | Sources / extraction |
| commitExtraction | POST /extractions/commits | P1 | Gated | Sources / extraction |
| previewMerge | POST /merges/plans | P1 | Gated | Lifecycle / merge |
| commitMerge | POST /merges/commits | P1 | Gated | Lifecycle / merge |
| stageImport | POST /imports/uploads | P1 | Gated | Exchange |
| previewImport | POST /imports/plans | P1 | Gated | Exchange |
| commitImport | POST /imports/commits | P1 | Gated | Exchange |
| prepareExport | POST /exports | P1 | Gated | Exchange |
| downloadExport | GET /exports/{id}/download | P1 | Gated | Exchange |
| discardPlan | DELETE /plans/{id} | P0 | Gated | Operations |
| getPlan | GET /plans/{id} | P0 | Gated | Operations |
| cancelOperation | POST /operations/{id}/cancel | P1 | Gated | Operations |
| listCaptures | GET /items/{id}/captures | P0 | Gated | Item |
| getExport | GET /exports/{id} | P1 | Gated | Exchange |

| Group | Required authorization | Negative acceptance test |
| --- | --- | --- |
| Session / credential | Authenticated principal or login admission; account-specific credential/version; generic auth failures; CSRF for unsafe actions. | Two accounts, reset A does not revoke B; wrong origin/CSRF; throttle fairness. |
| Catalog | System plus current account custom values; no foreign labels/counts. | A and B same custom label independently; cursor scoped. |
| Capture | Owner-bound draft, language, candidates, plan, expected heads and commit receipt. | Identical cross-account text; foreign plan and replay denied; row receipt reconciliation. |
| Item | Private owner and child references; owner scope before query; preserve revisions. | Foreign item/child/expected head; canonical same item; no shared source access. |
| Semantic context | Owner scope on meaning/usage and ancestors; validate lineage. | Foreign context ID and cross-owner parent rejected. |
| Classification | Private context/custom values or protected global values; owner-bound plans; inheritance unchanged. | Foreign value denied; protected system modification denied; same custom label allowed in A/B. |
| Relationships | Same-account endpoints; correct types/cycles; no cross-account grant as edge. | Foreign endpoint/id; no graph disclosure. |
| Examples / fragments | All source/target and origin references same account; plan owner and version checks. | Foreign fragment/source/plan; transitive origin checks. |
| Search | Scope account before ranking, counts, enrichment filter and paging; bind cursor; no shares in private results. | Foreign unique token, empty/count/rank/cursor comparisons; Inbox before paging. |
| Operations | Owner-bound jobs, plans, receipt and restore epoch; revalidate session and safe outcome. | Same receipt key across A/B, foreign plan/job, restored receipt. |
| Lifecycle / merge | Same account only, preserve redirects and erasure; invalidate dependent shares transactionally. | Foreign merge/redirect; source erasure revokes share. |
| History | All subjects/revisions/change sets same owner, no foreign retained payload; enforce origin erasure. | Foreign history UUID and mixed comparisons; restore redacted content denied. |
| Sources / extraction | Own sources, endpoints, occurrences, media, plans and lineage; safe locators. | Foreign occurrence/media and extraction span; no private locator leak. |
| Exchange | Account-scoped upload/artifacts/jobs, validate references and export selection, no received share export. | Foreign artifact/cursor, identical imported content independent; reauthorize download. |

## Candidate new API surface
Names and methods are discussion proposals. No final OpenAPI successor, no fixed endpoint count. Reuse existing plan/receipt infrastructure where safe but do not expose source-private plan fields to recipients.
| Method | Path | Purpose |
| --- | --- | --- |
| POST | /auth/register | Deferred public registration; initial invitation acceptance needs reviewed onboarding flow |
| GET/PATCH | /account/profile | Self profile; no arbitrary account selector |
| POST | /account/password | Self credential change, recent auth, session revocation |
| GET/PATCH | /account/preferences | Self sync if approved; device theme optional local |
| POST | /shares/previews | Owner preview selected fields, source heads and exact recipients; expiring plan |
| POST | /shares | Commit reviewed plan and grant with idempotency key |
| GET | /shares | Outgoing publications and grants |
| GET | /shares/received | Current account's active incoming grants |
| GET | /shares/{id} | Authorized publication DTO; no original item response |
| PATCH | /shares/{id} | Republish via reviewed preview and version; manage grants with explicit semantics |
| DELETE | /shares/{id} | Withdraw publication; individual grant revocation needs explicit subresource |
| DELETE | /shares/{id}/grants/{grantId} | Revoke one recipient, account scoped |
Invitation acceptance/operator provisioning, exact-recipient resolution, disable/delete/export and password recovery require policy design. No public listing of accounts. Introduce a distinct publication DTO with public-to-recipient publication/version IDs and allowlisted fields only, no private item/revision/source IDs. Preview/commit/republish, per-recipient revoke and error behavior must be contract-tested. Missing/unauthorized private resource both safe not-found; phase-gated routes remain gated; no authorization via guessed UUID. Update Go/TS generation and independent OpenAPI/contract checks only after approved contract.
