-- Synthetic operational rows before migration 5. The password hash is deliberately unusable.
BEGIN;
INSERT INTO pvo_ops.owner_account (id, username, password_hash, enabled)
VALUES ('20000000-0000-4000-8000-000000000030', 'synthetic-owner', 'invalid-synthetic-fixture', false);
INSERT INTO pvo_ops.session (token_hash, owner_id, credential_version, csrf_hash, issued_at, expires_at, last_seen_at)
VALUES (decode(repeat('11', 32), 'hex'), '20000000-0000-4000-8000-000000000030', 1,
        decode(repeat('22', 32), 'hex'), '2026-01-01 00:00:00+00', '2026-01-08 00:00:00+00', '2026-01-01 00:00:00+00');
INSERT INTO pvo_ops.operation_receipt (owner_id, idempotency_key, restore_epoch, operation_kind,
    request_verifier, outcome, committed_at, expires_at)
VALUES ('20000000-0000-4000-8000-000000000030', 'synthetic-receipt', '1970-01-01 00:00:00+00',
        'synthetic_fixture', decode(repeat('33', 32), 'hex'), '{"fixture":true}', '2026-01-01 00:00:00+00', '2026-01-08 00:00:00+00');
INSERT INTO pvo_ops.operation_job (id, owner_id, state, phase, completed_count, total_count, created_at, updated_at)
VALUES ('20000000-0000-4000-8000-000000000031', '20000000-0000-4000-8000-000000000030',
        'completed', 'fixture', 1, 1, '2026-01-01 00:00:00+00', '2026-01-01 00:01:00+00');
COMMIT;
