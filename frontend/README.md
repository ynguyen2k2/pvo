# PVO React workspace

The root `index.html` is the standalone design prototype. This folder contains the React, TypeScript and Vite app, which uses cookie-backed sessions and generated API v1.1 types. The app contains no demo vocabulary and keeps capture drafts in memory.

## Local development

Run the Go development API on `127.0.0.1:8080` with `PVO_ORIGIN=http://localhost:5173`. Follow the [repository setup](../README.md) for a migrated disposable PostgreSQL database and a local owner. From this directory, run `npm ci`, then `npm run dev` and open `http://localhost:5173`. The Vite proxy routes `/api` to Go. Run `npm run build` for a production bundle. The development proxy applies only to the development server.

## GitHub Pages preview

The Pages preview opens the React workspace with sample vocabulary and browser preferences. The standalone prototype is available at the site root and under `react/prototype/`. GitHub Actions verifies the prototype copies match. Run `npm run dev -- --mode pages-preview` for the same React preview locally. The regular app uses the Go API.

## Frontend structure

The app shell and browser routes are in `src/app`. Feature folders contain the screens and their typed API operations. `src/api/generated.ts` is generated from the same OpenAPI file as the Go interfaces. TanStack Query gives each authenticated workspace an in-memory cache which is cancelled and cleared on session loss or sign-out. Library and Inbox share search behavior and keep their search text in memory while opening an expression and returning to the list.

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

Appearance and the default capture language persist in browser storage for this origin. Quick Capture and Collection Studio use the same default language. Production validates it against the live catalog before using it. Private profile values, passwords and vocabulary drafts are excluded from browser storage.

The public React preview uses sample data. The Profile name and email and the Change password form illustrate the proposed account experience. Production uses the existing owner session and operator-managed password reset. Its profile and credential data need approved API support before they can be edited in the browser.
