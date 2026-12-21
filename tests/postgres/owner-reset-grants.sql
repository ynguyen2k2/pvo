-- Disposable owner-reset fixture only. The operator receives no catalog or receipt access.
BEGIN;
GRANT USAGE ON SCHEMA pvo_ops TO pvo_check_owner_reset;
GRANT SELECT (id, username, credential_version),
      UPDATE (password_hash, credential_version)
    ON pvo_ops.owner_account TO pvo_check_owner_reset;
GRANT SELECT (owner_id, revoked_at), UPDATE (revoked_at, recent_auth_until)
    ON pvo_ops.session TO pvo_check_owner_reset;
COMMIT;
