package persistence

import (
	"context"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"time"
)

var ErrCommitUnknown = errors.New("commit outcome requires reconciliation")

// Write is the low-level transaction primitive, not a complete domain mutation service.
// Callers must check session, expected heads, receipt, lineage and all final domain invariants.
// No domain HTTP routes are enabled until those layers exist.
func Write(ctx context.Context, p *pgxpool.Pool, fn func(pgx.Tx) error) (err error) {
	tx, e := p.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if e != nil {
		return e
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if e := tx.Rollback(cleanup); e != nil && !errors.Is(e, pgx.ErrTxClosed) && err == nil {
			err = e
		}
	}()
	if _, e = tx.Exec(ctx, "SELECT pg_advisory_xact_lock(70421,1)"); e != nil {
		return e
	}
	if e = fn(tx); e != nil {
		return e
	}
	if _, e = tx.Exec(ctx, "SET CONSTRAINTS ALL IMMEDIATE"); e != nil {
		return e
	}
	if e = tx.Commit(ctx); e != nil {
		if errors.Is(e, pgx.ErrTxCommitRollback) {
			return e
		}
		return fmt.Errorf("%w", ErrCommitUnknown)
	}
	return nil
}
