# React integration design

**Status: DESIGN PROPOSAL v0.1 — 2026-12-18.** Option B (personal accounts with sharing) selected by owner; subsequent detailed defaults are engineering proposals, not approval of a new schema, contract or implementation. Baseline: main 58731efe0e2323cac9d8194d8dc9d7055916f110. Preserve approved v1.1 and existing M0 gates until explicitly superseded.

Authoritative source: frontend/src (React/TypeScript/Vite), not frontend/preview/index.html. Reuse existing WorkspaceRoutes, ApiClient, generated types, AccessPage, KnowledgeSearch, CaptureDialog/CollectionStudio, ExpressionPage, VocabularyPage, SettingsPage, ProfilePage and ReceiptLookup. No separate frontend app.

| Actual surface | Proposed change |
| --- | --- |
| Login / AccessPage | Keep individual username/password; invitation activation only if approved; generic failures. |
| App / WorkspaceRoutes / WorkspaceLayout | Principal-keyed remount and QueryClient, cancel requests, clear drafts/selection/profile, handle 401 and account switch across tabs. |
| Library / Inbox | Private only, authenticated search; share list separate; derive Inbox without_meaning before paging. |
| CaptureDialog / CollectionStudio | Owner catalog and memory-only drafts; do not carry drafts across accounts; per-row preview/commit and receipts after gates. |
| ExpressionPage | Own item details; explicit Share button and preview dialog; never use this route for received projection. |
| Vocabulary / Languages | Global language catalog and own custom values; no foreign labels. |
| Settings / preferences | Device-global theme explicitly labeled if chosen; account capture language scoped by principal; do not store private knowledge/secrets. |
| Profile / Password | Remove production sample assumptions; real self endpoints only after approval; operator provisioning/reset interim. |
| ReceiptLookup | Account-scoped, clear keys/cache on account switch; unknown outcome reconciliation. |
| Shared with me (new) | Read-only publication list/detail; handle revoked/expired/unavailable, no source navigation or edit/copy/reshare. |
| Shared by me (new) | Owner publications/recipients, update preview, revoke one or all; confirm impact. |
| Share dialog (new) | Select exact recipient and fields/items; default private, visible projection preview and confirm; keyboard/touch focus. |

## Interaction sequence
Own Expression Details -> Share -> choose registered recipient by exact handle -> select fields -> preview sanitized snapshot -> confirm -> receipt -> manage outgoing access. Recipient Shared with me -> read approved snapshot; no Library membership. On private edits show shared version not automatically updated. Revoke confirmation names recipient and affected access. Handle 401, 404/withdrawn, 409 stale, phase unavailable, unknown commit and validation without fake success. Account switch invalidates old requests, query keys include account/scope, remount memory-only draft and profile state. Refresh/recheck active grant on focus and navigation; no-store; no offline private cache. No public Pages fixture used in production. Impeccable review, keyboard/accessibility and actual iPhone testing remain gates. UI design draft not implemented.
