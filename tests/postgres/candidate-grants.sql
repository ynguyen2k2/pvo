-- Fixture ACLs for the disposable runner only. Production grants require separate review.
BEGIN;
GRANT USAGE ON SCHEMA pvo, pvo_ops TO pvo_check_runtime;
GRANT SELECT ON pvo.language TO pvo_check_runtime;
GRANT SELECT (id, username, password_hash, credential_version, enabled, restore_epoch)
    ON pvo_ops.owner_account TO pvo_check_runtime;
GRANT SELECT (token_hash, owner_id, credential_version, csrf_hash, issued_at, expires_at, last_seen_at, revoked_at),
      INSERT (token_hash, owner_id, credential_version, csrf_hash, issued_at, expires_at, last_seen_at),
      UPDATE (last_seen_at, revoked_at) ON pvo_ops.session TO pvo_check_runtime;
GRANT SELECT (owner_id, idempotency_key, restore_epoch, blocked, expires_at, outcome)
    ON pvo_ops.operation_receipt TO pvo_check_runtime;

GRANT USAGE ON SCHEMA pvo, pvo_ops TO pvo_check_backup;
GRANT SELECT ON ALL TABLES IN SCHEMA pvo, pvo_ops TO pvo_check_backup;
GRANT SELECT ON public.goose_db_version TO pvo_check_backup;
GRANT SELECT ON SEQUENCE public.goose_db_version_id_seq TO pvo_check_backup;
COMMIT;
