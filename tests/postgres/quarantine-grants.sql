-- Disposable recovery drill only. Keep this role disabled outside offline quarantine.
BEGIN;
GRANT USAGE ON SCHEMA pvo_ops TO pvo_check_quarantine;
GRANT SELECT (restore_epoch), UPDATE (restore_epoch)
    ON pvo_ops.owner_account TO pvo_check_quarantine;
GRANT SELECT (revoked_at), UPDATE (revoked_at)
    ON pvo_ops.session TO pvo_check_quarantine;
GRANT SELECT (blocked), UPDATE (blocked, request_verifier, outcome)
    ON pvo_ops.operation_receipt TO pvo_check_quarantine;
GRANT SELECT (state, updated_at), UPDATE (state, phase, lease_until, safe_error_code, updated_at)
    ON pvo_ops.operation_job TO pvo_check_quarantine;
COMMIT;
