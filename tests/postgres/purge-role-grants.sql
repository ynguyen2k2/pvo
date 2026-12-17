-- Disposable privilege fixture for historical redaction and receipt invalidation.
BEGIN;
GRANT USAGE ON SCHEMA pvo, pvo_ops TO pvo_check_purge;
GRANT SELECT (id), UPDATE (retention)
    ON pvo.revision TO pvo_check_purge;
GRANT SELECT (revision_id, component_key), UPDATE (component_state, retained_value)
    ON pvo.revision_component TO pvo_check_purge;
GRANT SELECT (owner_id, idempotency_key), UPDATE (blocked, request_verifier, outcome)
    ON pvo_ops.operation_receipt TO pvo_check_purge;
COMMIT;
