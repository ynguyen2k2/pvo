# PVO — Codex integration handoff

Recorded 2026-12-17. Integration staging branch, not a release or a verified full-stack build.

## Start here
Open the existing Windows workspace `D:\Desktop\Project\go\pvo` in Codex. First inspect hostname, current directory, Git status (including untracked files), branch, remotes and local-only commits. Do not discard local work, overwrite files, reset --hard, clean, force-push, or automatically merge unrelated histories. Verify the correct repository. Fetch remote refs; if the local working tree is clean and its history can safely switch, check out `integration/codex-handoff`. Otherwise preserve local work and agree on the appropriate reconciliation; do not replace the local backend with a mockup. Use Git checkpoints in the existing repo, not repeated version folders. Keep secrets and personal data out of Git.

## Sources in this branch
- Backend parent: `92f9a87343eb311b18d29570eb759e705861c8e6` (`backend/m0-integration`), including approved references, migrations, API and CI.
- Approved frontend parent: `886d7f92658ebcd6b83231c88edd0378e6017198` (`main`); root `index.html` is the latest merged standalone HTML **prototype**, not production React code.
- `docs/ux/review/latest-frontend-draft.html`: exact snapshot from `b861110a84e627523e7bd0a678ddc2e01f92b4ea`, stacked PRs #11 Pattern, #12 Comparison, #13 Practice Desk. These are still draft, browser verification and review pending; not an approved release baseline. Keep the two references distinct.
- Deferred adaptive learning archive: documents copied from PR #14, `910ed4f00915aaeeb79b8611f6ffb47d27ac988a`, excluding its supplemental AGENTS.md. Backend AGENTS.md, PRODUCT.md, DESIGN.md, API and approved baselines remain authoritative and unchanged.
- Main, original backend branch and PR branches are not modified by this staging integration.

## Read before changes
`AGENTS.md`, `PRODUCT.md`, `DESIGN.md`, `README.md`, `docs/APPROVAL.md`, `docs/IMPLEMENTATION_STATUS.md`, `docs/BACKEND_CI.md`, `docs/ux/UI_UX_Design.md`, `docs/ux/Impeccable_Workflow.md`, `api/openapi.yaml`, then the handoff and roadmap. The backend documents are available on this branch; earlier archive statements about them being absent refer to the frontend-only main branch. Reconcile supplemental roadmap/readiness with authoritative specs. No approval is implied by copying future documents.

## Implementation order
1. Inventory local code and tools: Go version against backend/go.mod (1.27.0 declared), Node, package manager, Docker/Compose, PostgreSQL 18, sqlc, Goose, oapi-codegen. Inspect actual CI run results, logs, dependency lockfiles and generator outputs. Verify existing local React/TypeScript/Vite source; the fetched backend branch did not contain frontend/package.json or frontend/src/App.tsx, although README describes a shell. Recover local source if present; do not claim it exists remotely. If absent, propose creating production frontend/ according to approved UX and obtain approval for material deviations.
2. Establish a local reproducible development baseline. Use README and CI as guidance, adapting commands to the actual Windows/WSL environment. Use disposable PostgreSQL only; inspect configuration before running commands. No real data or production credentials. Verify independent OpenAPI validation, generator outputs, Go compile/vet/race tests, Goose migrations and reference audits, role/security/receipt/concurrency/restore evidence. Do not weaken security or skip failures. Do not enable domain writes until approved M0 gates close. Five groups FR-037/053/055/056/057 remain open in the documented status; confirm current evidence.
3. Review the latest standalone prototype locally (including 320/390/768/1440px, keyboard/focus, interaction and real iPhone checks); retain approved designs and clearly distinguish candidate UI changes. Verify PR dependency order and approval before merging original PRs.
4. Prepare an incremental React production UI plan based on the approved prototype, not a wholesale rewrite or embedding the in-memory mock as production. Use approved React/TypeScript/Vite, Tailwind and shadcn/ui direction. Map screens to API v1.1 operations; typed generated transport, server error states, auth/session/CSRF, loading/empty and PHASE_UNAVAILABLE behavior. Use loopback Vite proxy to Chi; implement only supported endpoints. No private knowledge, fake success, invented API, disabled-route workaround, or client-side bypass of server invariants.
5. Run actual local frontend and backend with a disposable database, verify health/readiness and authentication first, then allowed workflows. Record commands, versions, test results, blocked paths and exact changes in implementation status. No public deployment or remote push unless separately requested. M1 follows M0 acceptance.
6. Review ALR-01 as architecture readiness only, in docs/architecture/adaptive-learning-readiness.md. Keep adaptive learning, exposure telemetry, FSRS, learning analytics and Home v2 deferred. No new schema/API/domain behavior without approval.

## First Codex response
Report observed local workspace, current branch, remote, dirty files/local-only commits, installed tool versions, available frontend/backend paths, CI evidence and immediate blockers. Propose a minimal safe integration sequence; proceed with non-destructive local inspection and authorized development, stopping at approval/security gates. Do not present a mockup or successful syntax check as full integration.

## Completion evidence
One local repository with verified backend and production frontend sources (plus distinct prototype references); documented compatible builds, local runtime tests and accurate M0 status. Any unavailable tools, missing source or unapproved requirements remain explicit blockers. Do not claim completion until actual evidence exists.
