-- +goose Up
-- Implementation candidate. No production role grants yet.
CREATE SCHEMA pvo_ops;
REVOKE ALL ON SCHEMA pvo_ops FROM PUBLIC;
CREATE TABLE pvo_ops.owner_account (
 id uuid PRIMARY KEY, singleton boolean NOT NULL DEFAULT true UNIQUE CHECK (singleton),
 username text NOT NULL UNIQUE CHECK (char_length(username) BETWEEN 1 AND 128),
 password_hash text NOT NULL, credential_version bigint NOT NULL DEFAULT 1 CHECK (credential_version > 0),
 enabled boolean NOT NULL DEFAULT true
);
CREATE TABLE pvo_ops.session (
 token_hash bytea PRIMARY KEY CHECK (octet_length(token_hash)=32),
 owner_id uuid NOT NULL REFERENCES pvo_ops.owner_account(id), credential_version bigint NOT NULL,
 csrf_hash bytea NOT NULL CHECK (octet_length(csrf_hash)=32),
 issued_at timestamptz NOT NULL, expires_at timestamptz NOT NULL, last_seen_at timestamptz NOT NULL,
 recent_auth_until timestamptz, revoked_at timestamptz,
 CHECK (expires_at > issued_at AND last_seen_at >= issued_at)
);
CREATE INDEX session_owner ON pvo_ops.session(owner_id);
CREATE INDEX session_expiry ON pvo_ops.session(expires_at);
CREATE TABLE pvo_ops.operation_receipt (
 owner_id uuid NOT NULL REFERENCES pvo_ops.owner_account(id), idempotency_key text NOT NULL,
 restore_epoch timestamptz NOT NULL, operation_kind text NOT NULL,
 request_verifier bytea CHECK (octet_length(request_verifier)=32),
 outcome jsonb, committed_at timestamptz NOT NULL, expires_at timestamptz NOT NULL,
 blocked boolean NOT NULL DEFAULT false,
 PRIMARY KEY(owner_id,idempotency_key), CHECK (expires_at > committed_at),
 CHECK ((blocked AND request_verifier IS NULL AND outcome IS NULL) OR
        (NOT blocked AND request_verifier IS NOT NULL AND outcome IS NOT NULL))
);
CREATE INDEX receipt_expiry ON pvo_ops.operation_receipt(expires_at);
CREATE TABLE pvo_ops.operation_job (
 id uuid PRIMARY KEY, owner_id uuid NOT NULL REFERENCES pvo_ops.owner_account(id),
 state text NOT NULL CHECK (state IN ('queued','running','committing','completed','failed','cancelled','unknown')),
 phase text NOT NULL, completed_count bigint NOT NULL DEFAULT 0 CHECK (completed_count >= 0),
 total_count bigint CHECK (total_count >= completed_count), attempt integer NOT NULL DEFAULT 0 CHECK (attempt >= 0),
 lease_until timestamptz, receipt_key text, created_at timestamptz NOT NULL, updated_at timestamptz NOT NULL,
 safe_error_code text, artifact_ref uuid,
 CHECK (updated_at >= created_at)
);
-- Durable receipt admission, restore epoch management, role grants, and job state
-- transitions remain service implementation and verification gates. No user text here.
