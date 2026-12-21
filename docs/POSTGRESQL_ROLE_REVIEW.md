# M0 PostgreSQL role and operational schema review

This review covers the operational tables introduced by [migration 4](../backend/db/migrations/00004_operations.sql) and the restore epoch introduced by [migration 5](../backend/db/migrations/00005_restore_epoch.sql). It records candidate privileges and evidence required for production approval. The [approval record](APPROVAL.md) leaves the operational DDL and production privileges open for review.

## Role boundaries

| Role | Candidate access | Evidence needed before production use |
| --- | --- | --- |
| Migration owner | Owns the application schemas and applies Goose migrations. Handles provisioning only through the operator procedure | Verify object ownership, migration ledger, connection isolation and credentials under the intended hosting model |
| HTTP runtime | Read the language catalog, owner login verifier and required session columns. Create, refresh and revoke sessions. Read permitted receipt columns | Verify actual runtime credentials and grants. The runtime must be denied credential updates, receipt writes, verifier reads, domain writes, DDL, role escalation and grant delegation during M0 |
| Owner reset operator | Update the credential verifier and version and revoke existing sessions in the same transaction. Read only the columns used to identify the account and sessions | Exercise the actual CLI under a separate operator identity. Confirm the old password and session fail, a racing login cannot use the old credentials, and the role cannot read password hashes or token hashes |
| Backup | Read the data, ownership-related metadata and sequence state required for a logical backup | Keep the role and its credentials separate from application runtime. Verify the encrypted artifact and authorized access to it. A full logical backup includes sensitive operational rows |
| Restore operator and quarantine | Restore to an isolated target. In quarantine, revoke sessions, advance the restore epoch, block old receipts and reconcile interrupted jobs before reopening | Verify target ownership and grants, require separate operator credentials, close the temporary quarantine login, and verify the independent recovery copy while the source is unavailable |
| Purge operator | Grant only the reviewed historical redaction and receipt invalidation permissions for the purge workflow | Keep the login disabled outside the separately authorized operation. Production scope remains gated behind history and recovery acceptance |

Database `CONNECT` and `TEMPORARY` are independent of table and schema permissions. The disposable checks now exercise explicit database ACLs as well as actual role logins. In production, inventory the database owner, role memberships, any schema writable by application users, and object ACLs. Keep connection rules and privileges aligned. [PostgreSQL privileges](https://www.postgresql.org/docs/18/ddl-priv.html) · [Role membership](https://www.postgresql.org/docs/18/role-membership.html) · [Schema usage](https://www.postgresql.org/docs/18/ddl-schemas.html)

## Owner decision

Review and approve the permission boundaries above before using them outside the disposable fixture. The app account can sign in, manage session expiry and revocation, and read receipts. Database setup, password reset, backup and recovery use separate accounts. The role approval records the policy. The intended deployment must still verify the effective permissions.

The December 19 PostgreSQL 18.7 audit confirmed all 32 allowed runtime column permissions across pvo and pvo_ops. It found no extra tested column permissions, delegation, table-level delete, truncate, trigger or maintenance capabilities. The owner reset, backup, quarantine and purge fixture checks are recorded in [Implementation status](IMPLEMENTATION_STATUS.md).

## Operational schema

- **Owner and session.** The owner is a singleton and the account credential version must be positive. Go and the persistence layer still enforce credential transitions, absolute and idle expiry, revocation and session admission. Record the production operator identity and access policy before approving these shapes.
- **Receipts.** The database separates visible receipt data from the request verifier and enforces blocked receipt shape. Application checks still own request verification, retry admission, expiry, replay and restore-epoch reconciliation.
- **Jobs.** The table constrains known states and nonnegative progress. Review the service transitions, lease behavior and cancellation rules before enabling any job-writing route.
- **Restore epoch.** Treat epoch advancement, session revocation and interrupted-work handling as a single operator-controlled recovery step while application access is isolated. Reopening requires integrity verification and refreshed credentials.

## Recovery evidence still required

The local drill restored an encrypted database and role archive from a second physical disk while the source cluster was stopped. The source and staging were on D: (disk 0). The copy and target were on C: (disk 1). Backup age was approximately 1.6 seconds and local outage-to-verification was 36.0 seconds. The disks are in the same machine. FR-053 and NFR-021 also require an independently stored copy outside the primary VM or disk. The approved requirements archive records a 24-hour recovery-point objective, a four-hour recovery-time objective for small datasets, and daily backup with seven daily and four weekly recovery points. Measure age and total restore time through verification using the chosen storage and prepared recovery environment. [Approved requirements archive](baselines/PVO_Approved_Requirements_v1.0.zip)

The December 19 follow-up rejected a missing role archive, damaged ciphertext and an unrelated key before target startup. The intact copy then restored with the source stopped in 39.9 seconds from a synthetic backup approximately 1.5 seconds old. Ownership, migration ledger, integrity and quarantine checks passed. [Implementation status](IMPLEMENTATION_STATUS.md)

Run the disposable rehearsal with -RecoveryCopyRoot pointing to an approved existing directory on independently accessible storage and -PrimaryScratchRoot pointing to the source location. The selected directory receives encrypted artifacts and the manifest. The key and restore cluster stay in local scratch. The drill retrieves the archived files after source shutdown. The local December 19 rehearsal exercised this path without an off-instance destination.

Inspect the approved destination after scheduled runs with [the read-only retention checker](../tests/check-backup-retention.ps1). Pass the existing archive directory with -BackupDirectory. It reports the latest valid archive against the 24-hour recovery point and missing periods among the seven latest completed UTC days and four latest completed UTC weeks. Keep both the encrypted archive and its matching checksum. The checker does not rotate archives or verify decryption and restoration.

The operator drill needs an approved independent storage location, key custody and restore access before running there. The backup identity uses libpq authentication separate from the connection URL. Keep decryption material with the authorized recovery operator. Record the copy's timestamp, restore duration, ownership, migration ledger, receipt quarantine, and audit result. [PVO restore drill](../tests/run-postgres18-restore-drill.ps1) · [PostgreSQL logical backup](https://www.postgresql.org/docs/18/app-pgdump.html)
