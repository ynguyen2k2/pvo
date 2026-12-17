-- Disposable drill only. Keep the restored cluster offline while quarantining prior work.
BEGIN;
SELECT pg_advisory_xact_lock(70421, 1);
UPDATE pvo_ops.owner_account SET restore_epoch = greatest(
    date_trunc('second', clock_timestamp()), date_trunc('second', restore_epoch)) + interval '1 second';
UPDATE pvo_ops.session SET revoked_at = clock_timestamp() WHERE revoked_at IS NULL;
UPDATE pvo_ops.operation_receipt SET blocked = true, request_verifier = NULL, outcome = NULL
WHERE NOT blocked;
UPDATE pvo_ops.operation_job SET state = 'unknown', phase = 'restore_reconciliation',
    lease_until = NULL, safe_error_code = 'OUTCOME_UNKNOWN', updated_at = greatest(updated_at, clock_timestamp())
WHERE state IN ('queued', 'running', 'committing');
COMMIT;
