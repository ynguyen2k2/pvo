# PVO React workspace

The root `index.html` is the standalone design prototype. This folder contains the React, TypeScript and Vite app, which uses cookie-backed sessions and generated API v1.1 types. The app contains no demo vocabulary and keeps capture drafts in memory.

## Local development

Run the Go development API on `127.0.0.1:8080` with `PVO_ORIGIN=http://localhost:5173`. Follow the [repository setup](../README.md) for a migrated disposable PostgreSQL database and a local owner. From this directory, run `npm ci`, then `npm run dev` and open `http://localhost:5173`. The Vite proxy routes `/api` to Go. Run `npm run build` for a production bundle. The development proxy applies only to the development server.

## Screen-to-API map

| Screen or action | OpenAPI operation | Availability on the M0 backend |
| --- | --- | --- |
| Sign in, restore session, sign out | `login`, `getSession`, `logout` | Connected |
| Library | `searchKnowledge` with active scope | UI and typed request ready. Backend returns `PHASE_UNAVAILABLE`. |
| Inbox | `searchKnowledge` with active scope and `enrichmentFilter: without_meaning` | UI and typed request ready. Backend returns `PHASE_UNAVAILABLE`. |
| Expression detail | `getItem` | UI and typed request ready. Backend returns `PHASE_UNAVAILABLE`. The first pages of forms and meanings come from the response. |
| Quick Capture language selector | `getCatalog` | UI and typed request ready. Backend returns `PHASE_UNAVAILABLE`. |
| Quick Capture preview and save | `previewCapture`, `commitCapture` | Draft controls only. Preview and save are disabled through M0. Before opening the flow, wire explicit duplicate resolution and per-row receipt reconciliation for batch saves. |
| Receipt lookup | `getReceipt` | Connected on the local M0 backend with the receipt adapter. `unknown_or_expired` needs reconciliation before retry. |

Backend source and local verification changes are tracked separately from the frontend review branch. The frontend build can run independently. The authenticated flows need a compatible Go backend. For the current implementation evidence, see [Implementation status](../docs/IMPLEMENTATION_STATUS.md).
