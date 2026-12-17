# PVO UI/UX design v0.10 — Review candidate

Status: UX-01–08 design package, 2026-12-15. API v1.0 approved; UX proposals pending approval. SRS, ABR, FR/NFR, use cases, acceptance groups, M0–M4, Go/Chi, physical schema and HTTP contracts unchanged. No new learning, graph, collaboration, offline database or AI features. This is a design and a simulated browser prototype, not production React code.

## UX-01 — Information architecture

Primary object is a linguistic item, not a flashcard. Library is the landing page after authentication. The selected item has forms, separately addressable meanings and usages, classification, examples and relationships; P1 adds provenance and history. A shared capture command opens from anywhere. Vocabulary is distinct from item classification; recovery distinct from active search; exchange distinct from backup. Operation status and receipt reconciliation are cross-cutting. Operator tasks remain local CLI; guide is documentation, not a remote administration API.

## UX-02 — Navigation and screen inventory

| ID | Screen or surface | First phase | Purpose |
|---|---|---|---|
| UX-S01 | Sign in / session | P0 | Owner credentials, expired session, sign out; P1 reauth dialog |
| UX-S02 | Library / search | P0 | Active search, matching context, paged result list |
| UX-S03 | Quick capture / preview | P0 | Original text, language, optional type, candidate identity, confirmation |
| UX-S04 | Detailed capture | P0 | Draft item, meanings, usages, assignments, examples, forms; preview and commit |
| UX-S05 | Item and forms | P0 | Read and edit metadata, types, canonical/alternative forms, original captures |
| UX-S06 | Meaning / usage editor | P0 | Own definition, POS, description; separate context selection |
| UX-S07 | Classification editor | P0 | Eight dimensions, assignment state, effective values, value selectors |
| UX-S08 | Vocabulary | P0 | Fixed/extensible catalogs; create/rename/archive/reconcile; protected values |
| UX-S09 | Connections / examples | P0 | Eligible typed endpoints, inverse display, fragment editor, example reuse |
| UX-S10 | Operation center / shared plans | P0 | Paged review, discard, status, receipt reconciliation; P1 cancel |
| UX-S11 | Sources and occurrences | P1 | Source identity, episode/time/context, external media references |
| UX-S12 | Extraction / fragment promotion | P1 | Select text spans or fragment, resolve candidates, preview and commit |
| UX-S13 | Recovery / lifecycle | P1 | Archive, unarchive, soft delete, recover, redirect resolution, permanent erase |
| UX-S14 | Revisions and comparison | P1 | History pages, compare, change set, restore preview |
| UX-S15 | Merge workspace | P1 | Survivor, semantic equivalence, classification and edge conflicts |
| UX-S16 | Import workspace | P1 | Upload, map, review rows, selected commit, progress and outcome |
| UX-S17 | Export workspace | P1 | Complete native or selected export, dependencies/loss disclosure, download |
| UX-S18 | Operator guide | P0 | Backup verification, owner provisioning and retrieval audit; P1 controlled restore |

Desktop navigation: Library, Vocabulary, Connections, Operations; P1 Sources, Recovery, Exchange. Capture is always available. History and maintenance actions are contextual; detailed capture is a mode, not a separate product. A direct item route should reopen the same ID and optionally selected context; no sensitive text, secrets, plan tokens or receipt keys in URL. Client routing paths are proposed (not HTTP API paths): /login, /library, /items/:id, /vocabulary, /connections, /operations, /sources, /recovery, /exchange. P0 production hides unavailable P1 controls; disabled P1 nav in prototype is review-only. No user-created workspace or graph in MVP.

## UX-03 — Interaction specifications

### Capture, enrichment and search
1. Quick capture: focus original text; language defaults to last authorized/catalog choice (English initial); optional type(s); no meaning required. Normalize and check via previewCapture. Display original and proposed canonical form distinctly, candidates with context, offered choices (reuse/enrich/create distinct). Disable confirm for unresolved blocking choices. Cancel/discard without domain write; show confirmed outcome and navigate to returned identity. Detailed capture extends this same draft/preview/commit, with optional meanings/usages/classifications/examples. Preserve original data without silently replacing candidate identity. A form replacement is also preview-bound.
2. Item: canonical header, language, types, notes, separate pages for forms, captures, meanings, usages, edges. Select meaning before editing classification. Use inline add meaning/usage, full editing surface for longer text. Keep semantic scope visible. No item-level TMNRD, no mandatory enrichment. Meaning definition and usage description required. New meaning has unspecified defaults; new usage has inherited defaults for TMNRD/CEFR only. Explicit value count, Neutral Mode and General dialect exclusions, archived values and compatibility checked. Show all eight dimensions; state and effective value displayed separately. Function/Topic independent. Never label unspecified as neutral.
3. Search: All/Form/Meaning & usage modes; query, language, types, match types, eight dimension filters. Within each dimension multi-select OR, across dimensions AND; include Unspecified separately. Search by stable IDs using catalog, not display strings. Server returns actual match context and evidence; open matched meaning or usage. Keep selected result in sync with filters; if no current match, clear or label detail as outside results. Text search is lexical, not AI. Reset cursor on filter/sort change; load next page with server cursor (default 25, max 100); no unbounded client loading. Use debounced search (initial suggestion 250 ms) and abort obsolete read requests, never cancel writes implicitly. No persistent private browser cache.
4. Connections: pick source context, type, eligible target; browse inverse views without duplicate records; type-aware editor. Preview independent example reuse/create; link to most precise context; fragments separate, promote in P1. Unlink confirms only the relationship, not independent item deletion. P1 extraction uses Unicode code-point offsets, half-open, from original text; selections revalidated by API.

### Maintenance, exchange and recovery
5. Lifecycle: separate archive and recovery scope, show retained previous state; unarchive before edit or merge; recover to preceding state. Merged identities not editable, use resolution endpoint. Purge is exceptional P1 action with effect list, confirmation and 5-minute reauth; disclose that older backups can reintroduce erased content; no historical preview of purged content. Never claim physical media sanitization from logical delete. Independent related entities preserved.
6. History: list paginated revision cards; compare same subject compatible revisions; redact erased components; restore preview then confirmation creates new revision. Change-set viewer links affected subjects only when allowed. Merge selects eligible duplicate candidates and survivor; explicit semantic equivalence, show retained distinct meanings, inherited-value effects, canonical decisions, relationship conflicts and source preservation. Do not commit until all blocking choices resolved. No automatic undo of merge.
7. Import: choose native JSON/CSV/TSV/Markdown; staging and format mapping, language/header choice, row-level review with paged effects and conflicts; select eligible set, show counts and dependencies, explicitly exclude invalid rows, confirm atomic commit. No progress percentage without known denominator. Export: complete native JSON or selected format with dependency and history policy, disclose loss, authenticated download once ready. File limits match approved API (64 MiB upload, 10k selected rows candidate, 100/page). No direct sync or native media upload.
8. Operator guide: instruct owner setup/reset, backup create/verify, retrieval audit/rebuild; P1 restore plan/commit/verify. Actual CLI flags pending implementation. No public HTTP backup status or restore control assumed. Daily independent encrypted backup, 7 daily/4 weekly, RPO 24h, RTO 4h. Distinguish backup vs native exchange. No assertion of successful backup without operator evidence.

## UX-04 — Wireframe structure

Desktop (wide): navigation | search/filter/results | selected item. Header shows active location and capture. Detail header shows canonical, language, types and lifecycle. Meaning/Forms/Connections tabs; P1 History/Provenance. Meaning panel contains selectable meaning cards, context-specific assignment matrix, examples/usages. Full design spec also permits in-place editors or modal review. Plan layout: summary + effects/conflicts/choices + paginated review + footer confirm/discard. Import uses staged steps rather than giant table; narrow screen rows become cards. Merge has comparison columns wide, stacked comparison cards narrow. Sign-in is centered form with password reveal optional; no public signup. Empty/loading/error states explicit. Prototype.html demonstrates central flows; additional surfaces in screen inventory and these wireframes are not implemented.

## UX-05 — Design system proposal

Semantic tokens: canvas #F5F7F8, surface #FFFFFF, navigation #EDF1F2, text #202B35, muted #52616E, border #DCE2E8, accent #176B60, accent soft #E5F3EF, warning #8D4B16, danger #A32C37. System sans-serif, 15–16px body, 13px supporting labels, 19px section title, 27px page title. 4/8/12/16/24/32px spacing; 7px input radius, 10px panel radius. Compact but readable information density; color is never sole carrier of classification/lifecycle/error. Focus rings, real labels, keyboard operation, semantic headings, screen reader status, restore dialog focus, escape cancel without mutation; avoid hover-only actions. Aim for WCAG 2.2 AA; full accessibility and contrast audit pending. Production uses Tailwind and shadcn/ui; prototype uses standalone HTML/CSS/JS with no external dependencies. Light theme first; optional dark theme is not approved MVP scope. No new mandatory font or icon library.

## UX-06 — Responsive layouts

Trial breakpoints: <=650px mobile, 651–1000px compact desktop/tablet, >1000px wide. Desktop split pane. Production mobile prioritizes list -> item navigation with back preserving query and scroll; prototype now supports list/detail navigation and preserves query on back (scroll restoration remains pending). Mobile filters collapse into a drawer/sheet in production; keep capture reachable, targets ~44px, do not rely on drag/drop. Long comparison and review tables become labeled cards; avoid horizontal page overflow. Keyboard and safe-area handling, iOS Safari and real device validation required. No offline database; network loss shows disconnected state and preserves in-memory draft while page remains open. Reload/logout clears private cache/drafts. No automatic unsafe replay.

## UX-07 — Prototype and frontend state contract

Prototype is local sample data only: five demo items, active search using a subset of filters and simplified substring matching, item selection, alternate forms preview/commit, meaning add, meaning/usage Tone edit, duplicate choice and capture, phase switch, simple history display and workflow guide screens. No real authentication, API, persistence, full ranking, multi-select or production eight-dimension editing. No actual source/media ingestion, merge, purge, import/export or recovery. Aviation is illustrative custom Register, not a newly approved seed value. Demo changes are in memory and resettable. No network access, no real user content. The prototype uses convenience single usage per sample meaning only; production supports multiple usages with independent identities and optional usage. It shows one usage/example string for illustration, not authoritative ownership.

Production TanStack Query keys include session scope, item/context IDs, cursor/filter and release availability. Keep expectedHeads from current reads; send all required affected heads or preview guards. Generated types are not domain validation. Use cookie credentials and memory-only CSRF; clear query cache on logout/401, require login without replaying unsafe request. For POST search attach CSRF too. No raw database errors. 422 field/rule error: keep draft and focus issue; 409 stale: reload/re-preview; unknown outcome: status and receipt with original key, no blind retries; 410 expired: re-preview; 403 reauth: prompt; 413/415: corrective guidance; 429/503: bounded retry on safe reads. 202: status polling, never success until confirmed. P1 cancel only before commit. Plan token and key in memory, expiry visible, discard before commit; no user-input wait holding server lock. No optimistic committed UI for irreversible/complex operations. Normal save only marks success after confirmed outcome, no-op does not fabricate revision. After commit invalidate affected item, context, catalog/search, edge and history caches as applicable. Use live status for progress; distinguish pending/committing/completed/failed/unknown. All API conditions in v1.0 remain binding.

## UX-08 — Traceability and verification

Traceability.md lists all 71 actual operation IDs and direct FR refs, with screen assignment; operator-only obligations separately linked. No new HTTP operations. Browser smoke checks cover a subset of prototype interactions, not AC-FR or release gates. API metadata updated to approved v1.0; endpoint/schema structure unchanged. Native serialization, operational DDL, dependency lock, full OpenAPI validation/codegen, real DB tests, security, performance, backups, erasure and hosting cost still gates.

## Proposed UX decisions for collective approval

| ID | Decision |
|---|---|
| UX-D01 | Library-first workspace and global quick capture |
| UX-D02 | Context-first meaning/usage editing; no item-level TMNRD |
| UX-D03 | Progressive capture with preview/confirm and explicit duplicate choice |
| UX-D04 | Context-evidenced search, bounded paging and explicit filters |
| UX-D05 | Shared safe plan/commit, progress, error and receipt patterns |
| UX-D06 | Quiet light design, semantic tokens and accessible keyboard/touch controls |
| UX-D07 | Desktop split view and mobile list/detail navigation |
| UX-D08 | P0/P1 visibility boundaries, separate CLI operator guide, contract-driven React implementation |

Approval authorizes UX direction, not production release. Full production UI implementation, keyboard/focus and real mobile tests, multi-value editing, integration, runtime acceptance and visual design refinement remain. Before M0, verify pinned generators, PostgreSQL migrations, operational DDL and environment. Then implement M0–M4 in approved order.

## v0.10 — Impeccable-informed refinement

PRODUCT.md, DESIGN.md, the library surface brief and Impeccable_Workflow.md define the proposed design workflow. Prototype uses flat result rows, plain classification values, visible search label, collapsible filters and mobile list/detail/back preserving query. Desktop global capture has a single primary button. Existing simulated operations retained. No official Impeccable detector run; guidance applied manually. All UX decisions remain pending review.

## v0.11 — Batch capture and Inbox proposal

See Batch_Capture_Change.md for scope, proposed API refinement, atomicity semantics and acceptance criteria. Single capture is retained. A multiple-sentence entry surface and derived no-meaning Inbox are implemented in the standalone prototype. No approved API/schema change has been made. The proposed Inbox search filter requires review before implementation.


## v0.12 — Batch language selection
One required shared language per batch, default English; each row retains that language through preview, duplicate resolution, save and resume. Match candidates only within the selected language. Display saved language in Inbox and item detail. Single capture shares the selector. Production uses stable language IDs from GET /catalog and existing capture request schemas; the approved seed currently contains only English. Japanese and Vietnamese are demo options, proposed additive catalog seeds before multilingual release, not yet approved or deployed. No database structure or API contract change for language selection. Mixed-language batches can be split into separate batches; no automatic detection.
