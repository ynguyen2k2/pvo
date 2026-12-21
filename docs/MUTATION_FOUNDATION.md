# M0 v0.2 — Mutation and history foundation

## Authored source
- `backend/internal/operations/mutation.go`: transport-independent mutation coordinator. The trusted adapter supplies canonical request bytes (including operation kind, expected heads and all semantic inputs); this canonicalization is not implemented yet. Receipt lookup follows authorization and precedes new-key admission. Identical live receipt replays return the recorded result without running the use case again. Different request, expired or blocked receipt and obsolete restore epoch fail. Complete guard-set comparison and live head checks precede work. Validated outcome and mandatory final-state policy precede the receipt write. No success is returned on runner error, including ambiguous commit.
- `backend/internal/persistence/mutation.go`: the pgx adapter binds these actions to the transaction-scoped write gate. It locks and checks owner/session rows, checks revision heads, and writes the bounded receipt outcome. The canonical request is used only to compute the verifier.
- `backend/db/migrations/00005_restore_epoch.sql`: operational-only restore epoch column. The disposable restore drill revokes sessions and advances the epoch to the next whole UTC second before reopening writes. Production recovery approval remains open. The migration affects the operational schema.
- `backend/internal/history/form.go`: the version-1 form snapshot codec keeps owner and text components separate and preserves the exact text and lineage supplied by the caller. The internal alternate-form edit uses the approved normalization policy before serialization and persists the typed components, origins and revision head in the receipt transaction. The live form replacement route remains gated.

## Boundaries and failure safety
- `Work.RequiredHeads` and `Work.ValidateFinal` are trusted domain callbacks, not client input. Every use case must supply its complete dependency closure and invariants; the generic service cannot prove these are complete.
- The result uses bounded ID/head lists; bulk/truncated outcomes and native-file serializers are not implemented. The authenticated receipt GET can reconcile committed writes in the development server. Receipt cleanup, erasure invalidation, request fingerprint canonicalization, secret storage/rotation and future job and staging receipt states remain gates.
- No domain writer is attached to the HTTP router. Login, session lookup, logout and authenticated receipt lookup run in the development API. The other 67 operations remain phase-gated. The canonical creation fixture exercises persistence through the internal mutation service.
- Form text lineage includes the owner and form plus any copied origins. The internal edit accepts direct lineage only and preserves the existing live origins. Copied-content edits, other component types, full lineage closure and reference/erasure semantics remain open.
- Database timestamps are used in candidate authorization and outcome creation. Exact commit timestamp semantics, real lock ordering and auth/restore races must be reviewed in live integration.

## Revision serialization coverage

The approved logical and physical design distinguishes eight revision subjects. Owned rows are serialized by their aggregate. Catalog references remain IDs, and references to independent records carry no copies of those records. [Physical design archive](baselines/PVO_Physical_Database_Design_v1.0.zip)

| Revision subject | Fields and owned rows | Local coverage |
| --- | --- | --- |
| Item | Language, designated form, lifecycle, notes, types, captures and capture-owned media | Typed snapshot and transactional recorder |
| Form | Owning item reference and original stored form text | Typed snapshot and transactional recorder |
| Meaning | Item reference, definition, part of speech, notes, lifecycle, assignments and fragments | Typed snapshot and transactional recorder |
| Usage | Meaning reference, description, notes, lifecycle, assignments and fragments | Typed snapshot and transactional recorder |
| Classification value | Dimension, label, nullable definition, origin, status and Dialect language IDs | Compatible seed-format serializer, PostgreSQL snapshot reader and shared transaction recorder |
| Relationship | Type, source and target references, explanation and review flag | Typed snapshot, PostgreSQL history round-trip and shared transaction recorder |
| Source | Title, kind, locator and notes | Typed snapshot, PostgreSQL history round-trip and shared transaction recorder |
| Source occurrence | Source and endpoint references, locator, context text, original text and occurrence-owned media | Typed snapshot, PostgreSQL history round-trip and shared transaction recorder |

The seeded classification history uses field.v1 with a version and value, including an explicit null definition for undefined values. New vocabulary writers still need authorization, dimension policy and complete transaction validation. The component registry does not define the native export format.

## Current integration evidence

The Go race suite and disposable PostgreSQL 18.7 runner verify typed history snapshots for all eight revision subjects, two-session stale edits and competing exact-match item creation, rollback after receipt insertion, and HTTPS reconciliation after interrupted commits. The production capture workflow remains gated. See [Implementation status](IMPLEMENTATION_STATUS.md) and the [backend plan](BACKEND_IMPLEMENTATION_PLAN.md) for test scope and remaining acceptance work.

## Historical development evidence
`tests/local-core-results.txt`: Go 1.23 dependency-free module, 19 top-level named tests plus 20 nested cases, race detector and vet passed. New tests cover replay past admission window, mismatched retry, stale/missing/duplicate heads, denied sessions, final-state rejection, blocked/expired/prior-epoch receipts and a simulated lost commit response. Form tests cover Unicode round-trip, deterministic lineage order, invalid inputs and lineage-only differences. Fake runner tests do not establish actual PostgreSQL atomicity.

`tests/baseline-results.txt`, `tests/contract-results.txt`, `tests/normalization-results.txt`: unchanged reference schema and API, 27 representative payload/enum checks, 14 Python normalization fixtures. No independent full OpenAPI validation, code generation, PostgreSQL migration execution, full Go build, React build, recovery drill or performance tests.

## Next integration gate

Complete and review the five M0 acceptance groups against the [backend plan](BACKEND_IMPLEMENTATION_PLAN.md) before enabling M1 routes. Production access and independent recovery evidence remain open.
