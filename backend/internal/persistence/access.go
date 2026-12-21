package persistence

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"pvo.local/backend/internal/access"
)

type AccessStore struct{ Pool *pgxpool.Pool }

func denied(e error) error {
	if errors.Is(e, pgx.ErrNoRows) {
		return access.ErrDenied
	}
	return e
}
func (s AccessStore) Account(ctx context.Context, user string) (a access.Account, e error) {
	e = s.Pool.QueryRow(ctx, `SELECT id::text,password_hash,credential_version FROM pvo_ops.owner_account WHERE username=$1 AND enabled`, user).Scan(&a.ID, &a.PasswordHash, &a.Version)
	return a, denied(e)
}
func (s AccessStore) Create(ctx context.Context, r access.Record) error {
	// Serialize session admission with password resets, then recheck the version
	// read before password verification.
	return Write(ctx, s.Pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `
			INSERT INTO pvo_ops.session (token_hash, owner_id, credential_version, csrf_hash, issued_at, expires_at, last_seen_at)
			SELECT $1, id, credential_version, $4, $5, $6, $7 FROM pvo_ops.owner_account
			WHERE id = $2::uuid AND credential_version = $3 AND enabled`,
			r.TokenHash[:], r.OwnerID, r.Version, r.CSRFHash[:], r.Issued, r.Expires, r.LastSeen)
		if err == nil && tag.RowsAffected() != 1 {
			return access.ErrDenied
		}
		return err
	})
}

const sessionColumns = "s.owner_id::text, s.credential_version, s.csrf_hash, s.issued_at, s.expires_at, s.last_seen_at"

const sessionEligibility = `
	WHERE s.token_hash = $1 AND s.csrf_hash = $2 AND s.owner_id = a.id
	  AND a.enabled AND s.credential_version = a.credential_version AND s.revoked_at IS NULL
	  AND $3::timestamptz < s.expires_at AND $3::timestamptz < s.last_seen_at + interval '24 hours'`

func (s AccessStore) ReadSession(ctx context.Context, token, verifier [32]byte, now time.Time) (access.Record, error) {
	return s.readSessionRow(ctx, "SELECT "+sessionColumns+" FROM pvo_ops.session s, pvo_ops.owner_account a"+sessionEligibility,
		token, verifier, now)
}

func (s AccessStore) TouchSession(ctx context.Context, token, verifier [32]byte, now time.Time) (access.Record, error) {
	return s.readSessionRow(ctx, `
		UPDATE pvo_ops.session s SET last_seen_at = GREATEST(s.last_seen_at, $3::timestamptz)
		FROM pvo_ops.owner_account a`+sessionEligibility+" RETURNING "+sessionColumns, token, verifier, now)
}

func (s AccessStore) readSessionRow(ctx context.Context, query string, token, verifier [32]byte, now time.Time) (access.Record, error) {
	var record access.Record
	var csrf []byte
	err := s.Pool.QueryRow(ctx, query, token[:], verifier[:], now).
		Scan(&record.OwnerID, &record.Version, &csrf, &record.Issued, &record.Expires, &record.LastSeen)
	if err != nil {
		return record, denied(err)
	}
	if len(csrf) != len(record.CSRFHash) {
		return record, errors.New("invalid csrf verifier")
	}
	copy(record.CSRFHash[:], csrf)
	record.TokenHash = token
	return record, nil
}

func (s AccessStore) Revoke(ctx context.Context, h [32]byte, n time.Time) error {
	return Write(ctx, s.Pool, func(tx pgx.Tx) error {
		_, e := tx.Exec(ctx, `UPDATE pvo_ops.session SET revoked_at=COALESCE(revoked_at,$2) WHERE token_hash=$1`, h[:], n)
		return e
	})
}
