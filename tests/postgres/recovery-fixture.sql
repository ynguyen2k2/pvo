-- Make the synthetic session active and put one interrupted job in the backup snapshot.
BEGIN;
UPDATE pvo_ops.owner_account SET enabled = true WHERE username = 'synthetic-owner';
UPDATE pvo_ops.session SET issued_at = transaction_timestamp() - interval '1 minute',
    last_seen_at = transaction_timestamp(), expires_at = transaction_timestamp() + interval '1 hour';
UPDATE pvo_ops.operation_receipt SET committed_at = transaction_timestamp(),
    expires_at = transaction_timestamp() + interval '1 hour';
INSERT INTO pvo_ops.operation_job (id, owner_id, state, phase, completed_count, total_count,
    lease_until, created_at, updated_at)
VALUES ('20000000-0000-4000-8000-000000000032', '20000000-0000-4000-8000-000000000030',
    'committing', 'fixture', 1, 2, transaction_timestamp() + interval '1 minute',
    transaction_timestamp(), transaction_timestamp());
COMMIT;
