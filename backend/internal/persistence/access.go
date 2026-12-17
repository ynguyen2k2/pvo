package persistence

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"pvo.local/backend/internal/access"
	"time"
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
func (s AccessStore) Touch(ctx context.Context, h [32]byte, n time.Time) (r access.Record, e error) {
	var csrf []byte
	e = s.Pool.QueryRow(ctx, `UPDATE pvo_ops.session s SET last_seen_at=GREATEST(s.last_seen_at,$2) FROM pvo_ops.owner_account a WHERE s.token_hash=$1 AND s.owner_id=a.id AND a.enabled AND s.credential_version=a.credential_version AND s.revoked_at IS NULL AND $2<s.expires_at AND $2<s.last_seen_at+interval '24 hours' RETURNING s.owner_id::text,s.credential_version,s.csrf_hash,s.issued_at,s.expires_at,s.last_seen_at`, h[:], n).Scan(&r.OwnerID, &r.Version, &csrf, &r.Issued, &r.Expires, &r.LastSeen)
	if e != nil {
		return r, denied(e)
	}
	if len(csrf) != 32 {
		return r, errors.New("invalid csrf verifier")
	}
	copy(r.CSRFHash[:], csrf)
	r.TokenHash = h
	return r, nil
}
func (s AccessStore) Revoke(ctx context.Context, h [32]byte, n time.Time) error {
	return Write(ctx, s.Pool, func(tx pgx.Tx) error {
		_, e := tx.Exec(ctx, `UPDATE pvo_ops.session SET revoked_at=COALESCE(revoked_at,$2) WHERE token_hash=$1`, h[:], n)
		return e
	})
}
