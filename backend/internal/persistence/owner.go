package persistence

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ResetOwnerPassword is used by the operator CLI. The HTTP runtime has no
// permission to change account credentials.
func ResetOwnerPassword(ctx context.Context, pool *pgxpool.Pool, username, hash string) error {
	return Write(ctx, pool, func(tx pgx.Tx) error {
		var ownerID string
		err := tx.QueryRow(ctx, `
			UPDATE pvo_ops.owner_account
			SET password_hash = $2, credential_version = credential_version + 1
			WHERE username = $1
			RETURNING id::text`, username, hash).Scan(&ownerID)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
			UPDATE pvo_ops.session SET revoked_at = statement_timestamp(), recent_auth_until = NULL
			WHERE owner_id = $1::uuid AND revoked_at IS NULL`, ownerID)
		return err
	})
}
