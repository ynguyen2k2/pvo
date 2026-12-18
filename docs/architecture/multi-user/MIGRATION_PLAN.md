# Forward migration and rollout

**Status: DESIGN PROPOSAL v0.1 — 2026-12-18.** Option B (personal accounts with sharing) selected by owner; subsequent detailed defaults are engineering proposals, not approval of a new schema, contract or implementation. Baseline: main 58731efe0e2323cac9d8194d8dc9d7055916f110. Preserve approved v1.1 and existing M0 gates until explicitly superseded.

## Before code
Freeze baseline and inventory actual local/remote migration ledger and account data; verify original owner mapping, no ambiguous orphan data, backup independently verified. Approve successor business/FR/NFR, domain/DB, authorization, OpenAPI and traceability; assess old M0 evidence. No real data loaded or migration executed.

## Staged execution (after approval)
1. Disposable clone, apply original five migrations, verify old reference audit and tests. Capture schema and fixture counts; retain archived baseline.
2. Add owner scope and system discriminator in forward migrations. Classify system seed values by verified seed IDs/origin; map all existing personal identities, change sets and operational resources to verified original account only. Check retired/erased markers, history and all lineage references; fail if ambiguous. Backfill while writes gated; reconcile counts and checksums without logging text.
3. Add unique/composite FKs, private-scope constraints, tenant indexes and updated views/audits. Validate constraints before enabling application. Review system/global exception and immutable owner trigger. Preserve canonical/revision deferral.
4. Update scoped Go/SQL interfaces and generated adapters, migration roles/runtime policies, session and pool context, account-aware queries; keep writes disabled. Prove no foreign reads/writes including direct SQL, duplicate candidates, history and search. Remove singleton constraint only after isolation is proven on staged schema; enable second synthetic account in quarantine test.
5. Extend account provisioning, login protection, receipt handling and recovery; rerun all five M0 groups plus multi-tenant tests. Keep global lock until evidence supports change.
6. Add publication/grant and dependency lineage storage, approved API and UI after private isolation passes; verify grant races, revocation and erasure, no cross-account source access. Only then controlled pilot with consented test accounts.
7. Production upgrade with maintenance window, verified backup, explicit approved mapping and forward validation. Fail closed and preserve evidence. Rollback to compatible previous application only if schema and security scope remain safe; otherwise restore verified backup into quarantine and reconcile epochs, revoked grants, erased content, jobs before reopening. Never downgrade tenant isolation or restore revoked content. No destructive reset.

## Recovery
Restore instance in quarantine, advance restore epochs/revoke sessions, invalidate blocked receipts and reconcile jobs; verify owner mappings and role grants. Retain independent minimal revocation/erasure evidence per approved policy; if not available, deny restored shares pending explicit republish and resolve erasure before reopening private content. Account export distinct from whole database backup. Operator privilege and independent off-instance backup retention still need evidence. Test fresh and populated upgrade, interrupted backfill, failed constraints, pool reuse, two-account recovery and backup deletion/retention policy.
