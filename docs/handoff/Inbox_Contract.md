# Inbox contract — API v1.1.0-rc.1 (proposed)

This is a reviewed change candidate, not a replacement for approved API v1.0 until accepted. 71 HTTP operations, 60 paths, 119 schemas; no new endpoint or response schema. SearchRequest adds one optional enum. Omitted and `any` are equivalent; clients must not emit new option against v1.0 servers. Existing API requests and response formats are preserved. A version-specific capability/release check is required before showing the Inbox.

## Request
`POST /api/v1/search` with authenticated session, trusted origin and CSRF per baseline.
```json
{"mode":"all","scope":"active","enrichmentFilter":"without_meaning","limit":25}
```
`languageIds` and `typeIds` may narrow results; catalog IDs, not labels. Use active scope only. `/recovery/search` rejects `without_meaning` (422); unknown enum is schema invalid. For an Inbox no text is necessary; lexical query, if provided, follows baseline ranking. No lexical match may be fabricated: for filter-only browsing use canonical match kind, filter matchType, canonical excerpt/form ID if available, empty matchedContexts. Existing semantic filters retain same-context semantics, so no-meaning items cannot satisfy a required explicit classification; Inbox UI initially offers language/type and form search, not semantic filters. Cursor fingerprint includes effective enrichmentFilter, scope, language, query and baseline filters. Apply predicate BEFORE pagination/ranking. Ordinary browse remains unchanged. Use deterministic baseline keyset order, with stable ID tie-break; a new meaning between requests can change membership, not a cross-request snapshot.

## Relational predicate (reference, not executable application query)
```sql
-- Integrate into approved search query before ranking/limit.
AND NOT EXISTS (SELECT 1 FROM pvo.meaning m WHERE m.item_id = k.id)
```
`k` is the knowledge item alias. The normal active/effective visibility guard remains mandatory. Existing meaning_owner index supports the anti-join; no index change without measurement. A retained archived/soft-deleted meaning row still counts as a meaning (not requeue automatically); if all meanings are permanently removed from current rows the item qualifies again. Historical revisions do not count. Merged/erased items must not appear. Adding first meaning removes item from Inbox only after confirmed commit; invalidate Inbox/search queries after mutation. A sentence with a meaning but incomplete TMNRD is not in Inbox; manual review completion is not modeled. Reused enriched item does not appear. This is explicitly a derived no-meaning view, not a persistent review queue.

## Batch capture client orchestration
Use existing `previewCapture` and `commitCapture`, one independent logical transaction per nonblank line. Language ID and optional type IDs remain frozen for the submitted batch. Use stable per-row commit idempotency key; new preview after stale plan, new key only for materially new confirmed request after known failure. Unknown outcome: reconcile receipt before progressing/retrying. No implicit merge; explicit reuse/create-distinct/skip choices. Never replay confirmed rows. Report counts and next unsaved raw line; stop does not roll back completed rows. Reuse preserves captured original and does not overwrite existing type/meaning. Existing receipt, plan and transaction constraints remain binding. 50 nonblank lines is proposed client limit, not a server bulk endpoint. Preserve order and raw lines. Resume retains selected language and rows while page remains open; durable refresh recovery is pending a reviewed storage/privacy approach. Logout clears sensitive client state. Use existing GET /catalog; no automatic language guessing.
