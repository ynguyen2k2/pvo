-- Operate on synthetic fixture rows under the disposable purge login.
BEGIN;
SELECT pg_advisory_xact_lock(70421, 1);
UPDATE pvo.revision
SET retention = 'partial'
WHERE id = '20000000-0000-4000-8000-000000000105';
UPDATE pvo.revision_component
SET component_state = 'redacted', retained_value = NULL
WHERE revision_id = '20000000-0000-4000-8000-000000000105' AND component_key = 'text';
UPDATE pvo_ops.operation_receipt
SET blocked = true, request_verifier = NULL, outcome = NULL
WHERE owner_id = '20000000-0000-4000-8000-000000000030' AND idempotency_key = 'synthetic-receipt';
SET CONSTRAINTS ALL IMMEDIATE;
\if :commit_probe
    COMMIT;
\else
    ROLLBACK;
\endif
