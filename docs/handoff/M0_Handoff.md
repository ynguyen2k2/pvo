# M0 implementation handoff — PVO foundation and safety

## Ordered work plan (not implementation status)
| Task | Scope | Exit evidence |
|---|---|---|
| M0-01 Repository and toolchain | monorepo; approved Go/Chi/sqlc/pgx/Goose, React/TS/Vite; pin tools and images; PRODUCT.md/DESIGN.md | clean builds and reproducible locks; official Impeccable install verified separately |
| M0-02 Database bootstrap | derive Goose migrations from approved 001/002 SQL; preserve original bytes; review four operational tables and schema metadata; approved language delta if accepted | fresh PostgreSQL 18 execution and integrity audit; fail-safe migration and seed tests |
| M0-03 HTTP contract | full independent OpenAPI validation; generate strict Chi handlers and TS types; explicit validation and phase gating | generated code compiles; contract tests; protected routes deny unauthenticated access |
| M0-04 Access | operator owner provisioning, Argon2id, session, origin/CSRF, revocation and rate bounds | FR-055 and security acceptance tests |
| M0-05 Write foundations | pgx transaction gate, sqlc WithTx, revision/head/change set, content lineage, receipts, validate final state | FR-037/056/057 rollback, no-op, two-session conflicts, commit ambiguity and no duplicate replay tests |
| M0-06 Backup and recovery | pg_dump/pg_restore, age encryption, independent copy, operator-only restore verification with synthetic persistent fixture | FR-053 verified independent restore, integrity checks, recovery timings, no false success |
| M0-07 Integration | development Compose and CI, structured safe logs, health/readiness, resource observations | reproducible integration on PostgreSQL; M0 gates passed; no public deployment before authorization and cost check |

M0 is complete only after the five approved FR acceptance groups and applicable NFRs are verified. P0 capture/enrichment begins in M1; M2 adds classification/search and Inbox. Full M3/M4 remain unchanged. No product repository has been created and no M0 application implementation is asserted by this document.

## Repo shape
`docs/`, `backend/cmd/pvo/`, `backend/internal/`, `backend/db/migrations/`, `backend/db/queries/`, `frontend/`, `infra/`, `tests/`, `benchmarks/`, `PRODUCT.md`, `DESIGN.md`. Preserve approved source documents and use separate migrations for changes. Do not deploy or enable paid infrastructure implicitly. No secrets in commits or generated artifacts.

## Unresolved runtime items
Operational DDL; revision/native serialization; actual PostgreSQL tests; independent OpenAPI validator and generators; runtime dependency pins; physical erasure and backups; GCP/Cloudflare cost, domain and IPv6; production benchmark at 1 GiB; iOS Safari/accessibility. None are waived.
