# PVO development instructions

Work in this repository in place; do not create a new versioned source directory for each change. Use Git commits for checkpoints. A ZIP is only a portable snapshot, not the working tree.

- Read `docs/APPROVAL.md`, `docs/IMPLEMENTATION_STATUS.md`, `PRODUCT.md` and `DESIGN.md` before changing functionality.
- Preserve approved requirements and 29-table domain schema. The authoritative API is `api/openapi.yaml` (v1.1). Do not edit approved reference SQL or archived baselines. Schema or contract changes require explicit review.
- Use Go, Chi, sqlc, pgx, Goose, PostgreSQL 18 and React/TypeScript/Vite. Keep domain validation independent of HTTP and persistence; do not bypass transaction, history, lineage, authorization or receipt requirements.
- M0 precedes M1; all five M0 acceptance groups remain open until integration evidence exists. Do not enable domain writes, load private data, deploy or weaken security to bypass a blocker.
- Use the Impeccable workflow in `docs/ux/Impeccable_Workflow.md`; do not mistake the standalone prototype for the live React UI.
- Run relevant checks and update implementation status for every change. State precisely which compiler, dependencies, test doubles and databases were used. Offline tests are not full-stack acceptance evidence.
- Do not put credentials, backups, real linguistic data or private configuration in Git. No remote push or paid infrastructure without explicit request.
