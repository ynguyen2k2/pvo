package persistence

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"pvo.local/backend/internal/access"
	"pvo.local/backend/internal/generated/dbgen"
	"pvo.local/backend/internal/operations"
)

type MutationRunner struct{ Pool *pgxpool.Pool }
type MutationTx struct{ tx pgx.Tx }

func (r MutationRunner) Run(ctx context.Context, fn func(operations.Tx) error) error {
	return Write(ctx, r.Pool, func(tx pgx.Tx) error { return fn(MutationTx{tx}) })
}
func (m MutationTx) Authorize(ctx context.Context, owner string, hash [32]byte) (epoch, now time.Time, e error) {
	e = m.tx.QueryRow(ctx, `SELECT a.restore_epoch,clock_timestamp() FROM pvo_ops.owner_account a JOIN pvo_ops.session s ON s.owner_id=a.id WHERE a.id=$1::uuid AND s.token_hash=$2 AND a.enabled AND a.credential_version=s.credential_version AND s.revoked_at IS NULL AND clock_timestamp()<s.expires_at AND clock_timestamp()<s.last_seen_at+interval '24 hours' FOR UPDATE OF a,s`, owner, hash[:]).Scan(&epoch, &now)
	if errors.Is(e, pgx.ErrNoRows) {
		e = access.ErrDenied
	}
	return
}
func (m MutationTx) Lookup(ctx context.Context, owner, key string) (*operations.Receipt, error) {
	var r operations.Receipt
	var verifier, raw []byte
	e := m.tx.QueryRow(ctx, `SELECT restore_epoch,expires_at,blocked,request_verifier,outcome FROM pvo_ops.operation_receipt WHERE owner_id=$1::uuid AND idempotency_key=$2`, owner, key).Scan(&r.Epoch, &r.Expires, &r.Blocked, &verifier, &raw)
	if errors.Is(e, pgx.ErrNoRows) {
		return nil, nil
	}
	if e != nil {
		return nil, e
	}
	if !r.Blocked {
		if len(verifier) != 32 {
			return nil, operations.ErrInvalid
		}
		copy(r.Verifier[:], verifier)
		if e = json.Unmarshal(raw, &r.Outcome); e != nil {
			return nil, e
		}
	}
	return &r, nil
}
func (m MutationTx) CheckHeads(ctx context.Context, heads []operations.Head) error {
	queries := dbgen.New(m.tx)
	for _, h := range heads {
		var subjectID pgtype.UUID
		if err := subjectID.Scan(h.SubjectID); err != nil {
			return operations.ErrInvalid
		}
		id, e := queries.GetRevisionHead(ctx, subjectID)
		if errors.Is(e, pgx.ErrNoRows) {
			return operations.ErrConflict
		}
		if e != nil {
			return e
		}
		if id.String() != h.RevisionID {
			return operations.ErrConflict
		}
	}
	return nil
}
func (m MutationTx) Save(ctx context.Context, q operations.Request, r operations.Receipt) error {
	raw, e := json.Marshal(r.Outcome)
	if e != nil {
		return e
	}
	_, e = m.tx.Exec(ctx, `INSERT INTO pvo_ops.operation_receipt(owner_id,idempotency_key,restore_epoch,operation_kind,request_verifier,outcome,committed_at,expires_at) VALUES($1::uuid,$2,$3,$4,$5,$6::jsonb,$7,$8)`, q.OwnerID, q.Key, r.Epoch, q.Kind, r.Verifier[:], string(raw), r.Outcome.CommittedAt, r.Expires)
	return e
}
