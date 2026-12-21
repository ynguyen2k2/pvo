# PVO backend implementation plan

## Start here

**Current milestone is M0.** Continue on `integration/codex-handoff`. The approved [OpenAPI v1.1 contract](../api/openapi.yaml) defines 71 operations under `/api/v1`. Go currently serves login, session lookup, logout and receipt lookup. The other 67 operations are listed in [PendingRoutes](../backend/internal/httpapi/routes.go) and return `503 PHASE_UNAVAILABLE` through the phase gate. `/healthz` and `/readyz` are separate service checks.

Use the [approval record](APPROVAL.md), [approved requirements archive](baselines/PVO_Approved_Requirements_v1.0.zip), [M0 handoff](handoff/M0_Handoff.md) and [current implementation evidence](IMPLEMENTATION_STATUS.md) to make release decisions. The prototype defines the approved screen interactions. OpenAPI defines the HTTP behavior. Preserve the approved database schema and business rules.

## Milestone order

| Milestone | Work | Exit evidence |
| --- | --- | --- |
| M0 · Safety and foundations | Authentication, migration and PostgreSQL roles, validation, atomic history, receipts, conflicts and verified recovery | All five M0 acceptance groups have reviewed evidence against a disposable PostgreSQL 18 environment and the approved operator procedures |
| M1 · Core knowledge | Catalog, normalization, identity resolution, quick and detailed capture, item reads, forms, meanings and usages | Real capture through the frontend and Go API proves successful, rejected, stale and uncertain outcomes. Confirmed data carries the expected revisions and receipt |
| M2 · Classification and retrieval | Effective classification, controlled vocabulary, relationships, examples and fragments, search, derived Inbox, and operation progress where the contract requires it | Combined search and classification preserve context and visibility. Inbox membership, pagination and refresh pass against persisted data |
| M3 · Maintenance and provenance | Lifecycle, recovery search, revision history and comparison, eligible revision restore, source and occurrence tracking, media references, promotion and assisted extraction | Archive and recovery transitions, provenance and history pass. Permanent erasure follows history, recovery and privilege verification |
| M4 · Merge, exchange and full recovery | Assisted merge, import staging and commit, native/selected export and full backup restore | Verify conflicts and atomicity, approved exchange behavior, and a complete recovery rehearsal with integrity checks |

Adaptive Learning stays deferred under the [project roadmap](ROADMAP.md).

## M0 checklist

All five acceptance groups are open. Existing local checks provide partial evidence. Record new results and gaps in [Implementation status](IMPLEMENTATION_STATUS.md).

| Gate | Verified locally | Remaining acceptance work |
| --- | --- | --- |
| **FR-055 · Authenticate access** | HTTPS login, logout and session deadlines. Origin and CSRF rejection, rate limits, password reset race, write-time session expiry, rejected requests preserving the idle deadline, and all 67 pending routes fail closed for unauthorized sessions. Candidate roles exercised in PostgreSQL, including the exact runtime permission inventory | Go tests verified request-log redaction. Review the intended browser/proxy boundary. Approve production database roles. Apply recent-auth checks before enabling the gated destructive operations |
| **FR-037 · Record meaningful revisions** | Typed snapshots and a shared recorder for all eight subjects. PostgreSQL verified grouped creation and edits, retained ancestry, lineage-only change, no-op and rollback | Review serialization coverage and confirm each enabled writer supplies complete lineage and final invariants |
| **FR-056 · Validate and report outcomes** | Invalid form edits, final-state failures, rollback, replay and HTTPS receipt lookup before and after an interrupted commit | Review common validation and error reporting against the approved contract. Verify each future writer through its supported interface before enabling it |
| **FR-057 · Detect concurrent conflicts** | Two PostgreSQL sessions verified stale revisions and competing exact-match item creation, followed by explicit reconciliation with no silent overwrite | Review the M0 evidence. Revalidate complete candidate sets and M4 merge/import previews within their milestones |
| **FR-053 · Create and verify backup** | Encrypted synthetic restore from a separate disk on the same PC passed with the source cluster stopped. Missing archives, damaged ciphertext and unrelated keys were rejected before restore | A local fixture verified the retention checker. Confirm independently accessible storage, key custody, restore access and the scheduled backup inventory. Rehearse and measure recovery from that copy |

Run the existing [backend CI](BACKEND_CI.md), [disposable PostgreSQL checks](../tests/run-postgres18-checks.ps1) and [restore drill](../tests/run-postgres18-restore-drill.ps1) where relevant. Track the exact command, Go/PostgreSQL versions, commit, result and any skipped coverage. Require M0 acceptance before starting M1 feature implementation or opening gated domain routes.

## First M1 delivery · Collection Studio

Implement in this order after M0 acceptance. All paths below are relative to `/api/v1`.

| Step | API | Implementation and acceptance |
| --- | --- | --- |
| 1. Load languages | `GET /catalog` | Return approved catalog entries and stable IDs. Quick Capture and Collection Studio use the same catalog. Verify auth, phase behavior, active language handling, and the documented pagination/filter behavior |
| 2. Preview a row | `POST /capture/previews` | Preserve original text, normalize for matching and scope identity candidates to the submitted language. Verify visible choices and the documented plan behavior. Preview does not change the user's knowledge |
| 3. Commit a confirmed row | `POST /capture/commits` | Validate the plan, choices, heads and idempotency key as required by the contract. Persist the accepted domain change, history and receipt in one transaction. Verify the documented create, reuse, rejection, stale and replay responses |
| 4. Reconcile an uncertain result | `GET /receipts/{key}` | Reuse the existing read handler. Confirm durable outcome and safe receipt visibility. Treat `unknown_or_expired` as unresolved and follow reconciliation before retrying |
| 5. Open the result | `GET /items/{id}` and the relevant item subresource reads | Verify that confirmed capture opens the correct item and its available forms, meanings and captures. Use real API responses in React |

Batch capture is client orchestration over preview and commit. Freeze the selected language for the submitted batch, honor the approved per-row choices, preserve order and keep a stable idempotency key for each logical row commit. Reconcile an uncertain row before retrying or advancing. Previously confirmed rows survive a later row failure. The existing client batch limit is 50 nonblank rows. [Batch and Inbox handoff](handoff/Inbox_Contract.md)

After this slice, complete the remaining M1 forms, meanings and usages operations. Reuse the internal form-replacement preview where applicable and keep its HTTP route gated until matching plan, head, and atomic write requirements are covered.

### Collection Studio save acceptance

The current React screen edits local draft rows and uses the catalog client. It has no capture commit client or save action. The existing receipt client is available. These checks apply to the Collection Studio slice once M1 starts.

| Case | Evidence required |
| --- | --- |
| Prepare a row | Resolve the selected language to a catalog ID before preview. Freeze that ID with the submitted row. Send `draft.languageId` and the exact `draft.originalText` to `previewCapture`. Confirm a successful preview leaves the domain rows unchanged. |
| Review identity | Compare compatible candidates in the submitted language, including earlier committed rows. Display the offered reuse, distinct or skip choice. Reuse preserves original capture text and existing enrichment. |
| Commit once | `commitCapture` sends the reviewed `planId`, `planToken`, offered `choices` and `confirmed: true` with the required CSRF and idempotency headers. Verify `201` for new item creation and `200` for reuse or enrichment. In PostgreSQL, confirm the capture and typed history agree with the committed receipt. |
| Handle stale or expired review | After a known stale or expired response, preserve the draft and obtain a new preview. A changed decision requires a new confirmed request. |
| Handle interruption | Preserve the original commit key and reconcile via `getReceipt`. Advance only on a confirmed outcome or an explicit decision to stop or skip. Treat `202` as pending and `unknown_or_expired` as unresolved. Verify that retrying cannot duplicate a confirmed row. |
| Open the saved item | Verify how the frontend obtains the root item ID for both create and reuse. `MutationOutcome` contains untyped ID arrays and does not specify a root item field or ID order. Use the existing `Plan.targetId` for an unambiguous target and `PlanEffect.subjectId` or the selected candidate ID for a reviewed choice. The server plan must bind the root item ID and the committed outcome or receipt must confirm it before the frontend opens `getItem`. |
| Keep earlier rows | Save rows in order with independent commits. Simulate a later validation error and connection interruption. Previously confirmed rows stay saved, remaining text stays visible, and the user can resume the unresolved row. |

For a new item, the preview can assign a proposed UUID to its root `item` effect in the server plan without creating a database row. Confirmation creates that ID or rejects the stale plan. Reuse takes the explicitly selected candidate ID. The client checks the planned ID in the appropriate committed ID or head list and never relies on list position. The schema smoke examples verify that create and reuse previews can carry these references under OpenAPI v1.1. The transaction and browser behavior will be tested during M1.

## M2 delivery · Library and Inbox

1. Implement the classification, relationship and example rules that search and displayed details depend on.
2. Implement `POST /search` with authorized visibility, lexical/form behavior, same-context semantic filtering and deterministic pagination.
3. Derive Inbox with `scope: active` and `enrichmentFilter: without_meaning` before ranking and pagination. Retained archived or soft-deleted meaning rows still count as meanings. Verify ordinary search stays equivalent when the filter is omitted or `any`.
4. Exercise capture → Inbox → add the first meaning → refresh Inbox against real Go and disposable PostgreSQL. The existing item remains accessible through the Library under its normal visibility rules.

## Checklist for every backend change

- [ ] Identify the OpenAPI operation ID, allowed phase, linked FR and acceptance case.
- [ ] Keep transport, domain validation and persistence separate. Use generated Chi interfaces and sqlc queries where appropriate.
- [ ] Test authorization, input validation, response shape and documented errors. For writes, test rollback, history, receipts and conflict behavior where applicable.
- [ ] Independently validate OpenAPI and regenerate affected interfaces. Run relevant Go and PostgreSQL checks. Exercise the actual browser-to-Go path when the frontend uses the operation.
- [ ] Update the implementation evidence and enable only the approved route for the accepted phase.

**Next task** Review the database permission plan. The owner deferred the off-PC restore rehearsal. The verified local rehearsal used the Git-ignored project backup folder. The independent restore remains an open M0 acceptance item.
