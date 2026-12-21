# PVO — repository guidance

This file was added because no AGENTS.md existed on the inspected GitHub main branch. It supplements, not replaces, any approved guidance maintained in the local/backend repository. Verify and reconcile authoritative project documents before implementing changes.

## Development boundaries
- Preserve approved business rules, domain invariants, requirements, architecture, UI decisions and OpenAPI v1.1 contracts. Do not infer missing specifications or redefine approved behavior.
- Follow existing milestone and approval workflow; inspect current repository and implementation status before work. UI drafts require review before implementation/merge; preserve Quiet Intelligence and responsive behavior. Verify with relevant tests and disclose blockers.
- Keep documentation-only work separate from application changes. Do not merge unverified work or implement deferred proposals without explicit approval.
- Current GitHub main was inspected as a frontend mockup, not verified local backend source. Do not infer backend progress from it.

## Adaptive Learning
Adaptive Learning (PVO v2) is proposed and deferred. V1 architecture readiness is a proposed review milestone, not authorization to implement telemetry, SRS, analytics, recommendation engines, schema changes or new endpoints.
- [Roadmap](docs/ROADMAP.md)
- [ALR-01 readiness](docs/architecture/adaptive-learning-readiness.md)
- [Future Adaptive Learning index](docs/future/adaptive-learning/README.md)

Preserve stable backlog IDs, document open decisions and obtain approval before modifying requirements, API or persistence. Passive exposure is not successful recall; no fictional personal analytics. The project must remain usable without future modules.
# PVO development instructions

Work in this repository in place; do not create a new versioned source directory for each change. Use Git commits for checkpoints. A ZIP is only a portable snapshot, not the working tree.

- Read `docs/APPROVAL.md`, `docs/IMPLEMENTATION_STATUS.md`, `PRODUCT.md` and `DESIGN.md` before changing functionality.
- Preserve approved requirements and 29-table domain schema. The authoritative API is `api/openapi.yaml` (v1.1). Do not edit approved reference SQL or archived baselines. Schema or contract changes require explicit review.
- Use Go, Chi, sqlc, pgx, Goose, PostgreSQL 18 and React/TypeScript/Vite. Keep domain validation independent of HTTP and persistence; do not bypass transaction, history, lineage, authorization or receipt requirements.
- M0 precedes M1; all five M0 acceptance groups remain open until integration evidence exists. Do not enable domain writes, load private data, deploy or weaken security to bypass a blocker.
- Use the Impeccable workflow in `docs/ux/Impeccable_Workflow.md`; do not mistake the standalone prototype for the live React UI.
- Run relevant checks and update implementation status for every change. State precisely which compiler, dependencies, test doubles and databases were used. Offline tests are not full-stack acceptance evidence.
- Do not put credentials, backups, real linguistic data or private configuration in Git. No remote push or paid infrastructure without explicit request.

## Frontend library policy

- Use React, TypeScript, Vite, React Router, native CSS and SVG. Use Redux Toolkit and React Redux for shared client state, and React state for screen-local drafts.
- Use feature endpoints injected into one RTK Query API, the shared Axios client and types generated from OpenAPI v1.1. Keep API data in the query cache, preserve CSRF and cancellation, and avoid automatic mutation retries.
- Validate user input and selected response boundaries with Zod. Go remains authoritative. Keep passwords out of Redux actions and credentials, session tokens, drafts and private knowledge out of browser storage. Dispose of the workspace store on session changes.
- Keep package.json and package-lock.json synchronized. Verify dependency compatibility and run a clean install, generation, build and audit before marking a migration complete.
