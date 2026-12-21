package persistence

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"pvo.local/backend/internal/history"
)

func checkSeededClassificationHistory(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	rollback := errors.New("rollback classification history fixture")
	err := Write(ctx, pool, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, "SELECT id::text FROM pvo.classification_value WHERE origin = 'system' ORDER BY id")
		if err != nil {
			return err
		}
		ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return err
		}
		if len(ids) != 51 {
			return fmt.Errorf("expected 51 approved system values, got %d", len(ids))
		}
		m := MutationTx{tx}
		for _, id := range ids {
			live, err := m.classificationValueHistoryComponents(ctx, id)
			if err != nil {
				return err
			}
			head, err := loadRevisionHead(ctx, tx, id)
			if err != nil {
				return err
			}
			if head == nil || !matchesAggregateHead(head, head.ID, live) {
				return fmt.Errorf("seeded classification history differs for value %s", id)
			}
		}

		if _, err := tx.Exec(ctx, "DELETE FROM pvo.live_content_origin WHERE container_id = $1 AND component_key = 'label'", ids[0]); err != nil {
			return err
		}
		if _, err := m.classificationValueHistoryComponents(ctx, ids[0]); !errors.Is(err, history.ErrInvalidClassificationValue) {
			return fmt.Errorf("missing label lineage was not rejected: %v", err)
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatalf("seeded classification history: %v", err)
	}
	t.Log("All 51 approved system classification values match their stored revision heads, including null definitions and Dialect language lists.")
}
