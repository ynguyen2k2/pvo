package persistence

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"pvo.local/backend/internal/operations"
)

type ReceiptReader struct{ Pool *pgxpool.Pool }

func (r ReceiptReader) ReadReceipt(ctx context.Context, ownerID string, tokenHash [32]byte, key string) (*operations.ReceiptView, error) {
	var result operations.ReceiptView
	var expires *time.Time
	var raw []byte
	// Recheck the session and select the visible receipt in one database snapshot.
	err := r.Pool.QueryRow(ctx, `
		SELECT r.expires_at, r.outcome
		FROM pvo_ops.owner_account a
		JOIN pvo_ops.session s ON s.owner_id = a.id
		LEFT JOIN pvo_ops.operation_receipt r
		  ON r.owner_id = a.id AND r.idempotency_key = $3
		 AND r.restore_epoch = a.restore_epoch AND NOT r.blocked
		 AND statement_timestamp() < r.expires_at
		WHERE a.id = $1 AND s.token_hash = $2 AND a.enabled
		  AND s.credential_version = a.credential_version AND s.revoked_at IS NULL
		  AND statement_timestamp() < s.expires_at
		  AND statement_timestamp() < s.last_seen_at + interval '24 hours'`,
		ownerID, tokenHash[:], key).Scan(&expires, &raw)
	if err != nil {
		return nil, denied(err)
	}
	if expires == nil {
		return nil, nil
	}
	result.Expires = *expires
	if err := json.Unmarshal(raw, &result.Outcome); err != nil {
		return nil, err
	}
	if err := result.Outcome.Validate(); err != nil {
		return nil, err
	}
	return &result, nil
}
