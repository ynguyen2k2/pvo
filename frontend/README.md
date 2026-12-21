# PVO React workspace

The public prototype is maintained in `preview/index.html`. This folder also contains the React, TypeScript and Vite app, which uses cookie-backed sessions and generated API v1.1 types. Its production build uses the Go API and keeps capture drafts in memory.

## Local development

Run the Go development API on `127.0.0.1:8080` with `PVO_ORIGIN=http://localhost:5173`. Follow the [repository setup](../README.md) for a migrated disposable PostgreSQL database and a local owner. From this directory, run `npm ci`, then `npm run dev` and open `http://localhost:5173`. The Vite proxy routes `/api` to Go. Run `npm run build` for a production bundle. The development proxy applies only to the development server.

## GitHub Pages preview

GitHub Pages renders the HTML prototype directly at the site root using the source in `frontend/preview/index.html`. Run `npm run dev -- --mode pages-preview` to open the same prototype locally. The source uses synthetic vocabulary and keeps the prototype's existing layout and interactions.

## Frontend structure

The app shell and browser routes are in `src/app`. Feature folders inject typed endpoints into one RTK Query API that uses the shared Axios client. `src/api/generated.ts` is generated from the same OpenAPI file as the Go interfaces. Each authenticated workspace has its own Redux store. Session loss and sign-out cancel its active requests and clear its query cache. Login sends credentials directly through Axios. Library and Inbox share search behavior and keep search text in memory when opening an expression and returning to the list.

The browser routes are `/login`, `/library`, `/inbox`, `/items/:id`, and `/operations`. A production static host needs to serve the app entry point for these UI paths while routing `/api` to Go. Search terms, capture drafts and receipt keys stay out of URLs.

## Screen-to-API map

| Screen or action | OpenAPI operation | Availability on the M0 backend |
| --- | --- | --- |
| Sign in, restore session, sign out | `login`, `getSession`, `logout` | Connected |
| Library | `searchKnowledge` with active scope | UI and typed request ready. Backend returns `PHASE_UNAVAILABLE`. |
| Inbox | `searchKnowledge` with active scope and `enrichmentFilter: without_meaning` | UI and typed request ready. Backend returns `PHASE_UNAVAILABLE`. |
| Vocabulary | `getCatalog` with optional dimension and cursor | Read-only browsing. Backend returns `PHASE_UNAVAILABLE`. |
| Expression detail | `getItem` | UI and typed request ready. Backend returns `PHASE_UNAVAILABLE`. The first pages of forms and meanings come from the response. |
| Quick Capture language selector | `getCatalog` | UI and typed request ready. Backend returns `PHASE_UNAVAILABLE`. |
| Quick Capture preview and save | `previewCapture`, `commitCapture` | Draft controls only. Preview and save are disabled through M0. Before opening the flow, wire explicit duplicate resolution and per-row receipt reconciliation for batch saves. |
| Receipt lookup | `getReceipt` | Connected on the local M0 backend with the receipt adapter. `unknown_or_expired` needs reconciliation before retry. |

Backend source and local verification changes are tracked separately from the frontend review branch. The frontend build can run independently. The authenticated flows need a compatible Go backend. For the current implementation evidence, see [Implementation status](../docs/IMPLEMENTATION_STATUS.md).
## Browser preferences

The public prototype remembers appearance and language defaults in browser storage for this origin. Profile edits and passwords stay in the demo session. A user can explicitly save a prototype draft checkpoint for the current tab.

The React workspace also keeps appearance and default capture language in browser storage, and checks supported languages against the live catalog. Production uses the existing owner session and operator-managed password reset. Profile and credential changes need approved API support before they can be edited in the browser.
