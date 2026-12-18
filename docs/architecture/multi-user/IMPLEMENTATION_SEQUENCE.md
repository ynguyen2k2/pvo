# MUA-11 implementation preparation

**MUA-10 review v0.2 — 2026-12-18.** Proposed successor baseline. No existing requirement, schema, API or acceptance result is superseded. Source baseline: main 58731efe0e2323cac9d8194d8dc9d7055916f110; design parent a5b96c2ee3aac4d48caf0420ecbdef1823846a18.

This is a plan, not authorization to edit code or enable APIs. Entry gate: successor baseline reviewed, exact physical schema and API contract approved, critical threat/erasure decisions resolved, existing M0 evidence reconciled.

| Package | Scope | Exit evidence |
| --- | --- | --- |
| MU-WP01 | Finalize successor requirements/ABR/AC traceability; architecture decision record and scoped API draft. | All material deltas linked to old IDs; no unresolved critical policy. |
| MU-WP02 | Design exact forward schema migrations and role/RLS test fixtures; preserve immutable reference SQL. | Reviewable SQL plan, original owner mapping, system seed exception, fresh/populated disposable plan. |
| MU-WP03 | Implement ownership expansion and scoped persistence in isolation; keep singleton/write gates until proof. | All 29 table/view ownership audits, same-tenant FKs, no foreign read/write on real DB role. |
| MU-WP04 | Account provisioning and security; preserve stable sessions/receipts, reset target only. | 12 synthetic accounts possible, negative account tests, safe login throttles; no real data. |
| MU-WP05 | Revalidate M0 and core knowledge vertical slice in approved M1/M2 order. | FR-037/053/055/056/057 evidence, catalog/capture/search/enrichment persistence only after gate. |
| MU-WP06 | Publication/grant lifecycle and typed share API, after private isolation. | Projection preview/commit, recipient access, revoke, lifecycle/erasure/restore negatives. |
| MU-WP07 | React account isolation and sharing workspaces; generated clients and no simulated success. | Real API and same-tab/cross-tab cache/draft tests, keyboard/mobile. |
| MU-WP08 | Operational/account lifecycle, recovery, capacity and release validation. | Independent restore drill, tenant security suite, benchmark and reviewed release gates. |

Do not add a new frontend project, enable prototype APIs, edit immutable baselines, skip M0, or implement ALR. Execute in small local Codex work packages on existing repo. Report source revision, changed paths, commands/versions, pass/fail counts, assumptions and blockers after each action. No production deployment or destructive migration.
