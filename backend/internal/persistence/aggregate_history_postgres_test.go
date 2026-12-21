package persistence

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"pvo.local/backend/internal/history"
	"pvo.local/backend/internal/operations"
)

func checkAggregateHistorySnapshots(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	const (
		item       = "20000000-0000-4000-8000-000000000001"
		canonical  = "20000000-0000-4000-8000-000000000005"
		meaning    = "20000000-0000-4000-8000-000000000003"
		usage      = "20000000-0000-4000-8000-000000000004"
		occurrence = "20000000-0000-4000-8000-000000000008"
		capture    = "20000000-0000-4000-8000-000000000009"
		media      = "20000000-0000-4000-8000-000000000010"
		fragment   = "20000000-0000-4000-8000-000000000011"
	)
	rollback := errors.New("roll back aggregate history fixtures")
	err := Write(ctx, pool, func(tx pgx.Tx) error {
		// Existing domain fixtures contain the owned rows. Add trusted per-field
		// origin records in a transaction and roll them back after verification.
		fixtureOrigins := []struct {
			record, field string
			ids           []string
		}{
			{capture, "original_text", []string{item, capture, occurrence}},
			{media, "locator", []string{item, capture, media}},
			{meaning, "definition", []string{item, meaning}},
			{usage, "description", []string{meaning, usage}},
			{fragment, "text", []string{usage, fragment, occurrence}},
		}
		for _, field := range fixtureOrigins {
			for _, origin := range field.ids {
				if _, err := tx.Exec(ctx, "INSERT INTO pvo.live_content_origin VALUES ($1, $2, $3)", field.record, field.field, origin); err != nil {
					return err
				}
			}
		}
		unownedMedia := testUUID(t)
		if _, err := tx.Exec(ctx, "INSERT INTO pvo.identity VALUES ($1, 'media', 'live')", unownedMedia); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO pvo.media_reference (id, occurrence_id, media_kind, locator)
			VALUES ($1, $2, 'audio', 'synthetic-foreign-media')`, unownedMedia, occurrence); err != nil {
			return err
		}
		var dimension, value string
		if err := tx.QueryRow(ctx, `
			SELECT d.id::text, av.value_id::text FROM pvo.assignment_value av
			JOIN pvo.classification_value v ON v.id = av.value_id
			JOIN pvo.classification_dimension d ON d.id = v.dimension_id
			WHERE av.context_id = $1 AND d.code = 'tone'`, meaning).Scan(&dimension, &value); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO pvo.classification_assignment (context_id, dimension_id, state)
			VALUES ($1, $2, 'inherited')`, usage, dimension); err != nil {
			return err
		}
		m := MutationTx{tx}
		itemComponents, err := m.ItemHistoryComponents(ctx, item)
		if err != nil {
			return err
		}
		meaningComponents, err := m.MeaningHistoryComponents(ctx, meaning)
		if err != nil {
			return err
		}
		usageComponents, err := m.UsageHistoryComponents(ctx, usage)
		if err != nil {
			return err
		}
		for _, c := range itemComponents {
			if strings.Contains(c.Key, unownedMedia) || strings.HasPrefix(c.Key, "meaning:") ||
				strings.HasPrefix(c.Key, "form:") {
				return fmt.Errorf("item snapshot included independent content: %s", c.Key)
			}
		}
		for _, c := range usageComponents {
			if strings.Contains(c.Key, ":value:") {
				return errors.New("usage snapshot materialized an inherited value")
			}
		}
		for _, test := range []struct {
			components []history.Component
			key, text  string
			origins    []string
		}{
			{itemComponents, "canonical_form", canonical, []string{item, canonical}},
			{itemComponents, "capture:" + capture + ":original_text", "Synthetic\ncapture.", []string{item, occurrence, capture}},
			{itemComponents, "capture:" + capture + ":captured_at", "2026-01-01T00:00:00Z", []string{item, capture}},
			{itemComponents, "media:" + media + ":locator", "fixture-only", []string{item, capture, media}},
			{meaningComponents, "definition", "Synthetic meaning fixture.", []string{item, meaning}},
			{meaningComponents, "assignment:" + dimension + ":value:" + value, value, []string{meaning, value}},
			{usageComponents, "assignment:" + dimension + ":state", "inherited", []string{usage}},
			{usageComponents, "fragment:" + fragment + ":text", "Synthetic fragment.", []string{usage, occurrence, fragment}},
		} {
			index := slices.IndexFunc(test.components, func(c history.Component) bool { return c.Key == test.key })
			if index < 0 {
				return fmt.Errorf("missing PostgreSQL snapshot component %s", test.key)
			}
			c := test.components[index]
			slices.Sort(test.origins)
			var payload struct {
				Version int
				Text    string
			}
			if err := json.Unmarshal(c.Value, &payload); err != nil || payload.Version != 1 ||
				payload.Text != test.text || !slices.Equal(c.Origins, test.origins) {
				return fmt.Errorf("incorrect fixture payload or lineage for %s", test.key)
			}
		}
		if err := checkAggregateRevisions(t, ctx, m, item, meaning, usage); err != nil {
			return err
		}

		if _, err := tx.Exec(ctx, `DELETE FROM pvo.live_content_origin
			WHERE container_id = $1 AND component_key = 'original_text' AND origin_id = $1`, capture); err != nil {
			return err
		}
		if components, err := m.ItemHistoryComponents(ctx, item); !errors.Is(err, history.ErrInvalidItem) || components != nil {
			return errors.New("item snapshot accepted missing capture lineage")
		}
		if _, err := tx.Exec(ctx, `UPDATE pvo.classification_assignment SET state = 'unspecified'
			WHERE context_id = $1 AND dimension_id = $2`, meaning, dimension); err != nil {
			return err
		}
		if components, err := m.MeaningHistoryComponents(ctx, meaning); !errors.Is(err, history.ErrInvalidSemantic) || components != nil {
			return errors.New("meaning snapshot accepted a value on an unspecified assignment")
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatalf("aggregate history fixture: %v", err)
	}
	t.Log("PostgreSQL item, meaning and usage snapshots preserved owned fields and lineage, excluded independent content, and rejected inconsistent rows.")
}

func checkAggregateRevisions(t *testing.T, ctx context.Context, m MutationTx, item, meaning, usage string) error {
	t.Helper()
	const operation = "synthetic_aggregate_history"
	var now time.Time
	if err := m.tx.QueryRow(ctx, "SELECT clock_timestamp()").Scan(&now); err != nil {
		return err
	}
	targets := []aggregateRevisionTarget{
		{Kind: "item", SubjectID: item},
		{Kind: "meaning", SubjectID: meaning},
		{Kind: "usage", SubjectID: usage},
	}
	fixtureChangeSet := testUUID(t)
	for i := range targets {
		target := &targets[i]
		head, err := loadRevisionHead(ctx, m.tx, target.SubjectID)
		if err != nil {
			return err
		}
		target.PredecessorID, target.RevisionID = head.ID, testUUID(t)
		never := func() error { return errors.New("apply ran with an incomplete predecessor") }
		if _, err := m.recordAggregateRevisions(ctx, []aggregateRevisionTarget{*target}, testUUID(t), operation, now, never); !errors.Is(err, history.ErrIncompleteHistory) {
			return fmt.Errorf("marker predecessor: %v", err)
		}
		components, err := m.loadAggregateComponents(ctx, *target)
		if err != nil {
			return err
		}
		// Marker revisions are intentionally incomplete in the existing fixture.
		// Set up a typed predecessor without changing the fixture's durable rows.
		if err := appendRevision(ctx, m.tx, operation, history.Revision{
			ID: target.RevisionID, SubjectID: target.SubjectID, PredecessorID: target.PredecessorID,
			ChangeSetID: fixtureChangeSet, RecordedAt: now, Components: components,
		}); err != nil {
			return err
		}
		target.PredecessorID, target.RevisionID = target.RevisionID, testUUID(t)
	}
	noOpChangeSet := testUUID(t)
	noop, err := m.recordAggregateRevisions(ctx, targets, noOpChangeSet, operation, now, func() error { return nil })
	if err != nil || len(noop) != 0 {
		return fmt.Errorf("no-op recorded a revision: %v", err)
	}
	var exists bool
	if err := m.tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM pvo.change_set WHERE id = $1)", noOpChangeSet).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return errors.New("no-op recorded a change set")
	}
	newUsage := testUUID(t)
	targets = append(targets, aggregateRevisionTarget{Kind: "usage", SubjectID: newUsage, RevisionID: testUUID(t)})
	changeSet := testUUID(t)
	apply := func(tx pgx.Tx) error {
		for _, change := range []struct {
			query string
			args  []any
		}{
			{"UPDATE pvo.capture_record SET original_text = $2 WHERE item_id = $1", []any{item, "Synthetic changed capture."}},
			{"UPDATE pvo.meaning SET definition = $2 WHERE id = $1", []any{meaning, "Synthetic changed meaning."}},
			{"INSERT INTO pvo.live_content_origin VALUES ($1, 'description', $2)", []any{usage, item}},
			{"INSERT INTO pvo.identity VALUES ($1, 'usage', 'live')", []any{newUsage}},
			{"INSERT INTO pvo.knowledge_node (id, own_state) VALUES ($1, 'active')", []any{newUsage}},
			{"INSERT INTO pvo.semantic_context (id) VALUES ($1)", []any{newUsage}},
			{"INSERT INTO pvo.usage (id, meaning_id, description) VALUES ($1, $2, 'Synthetic new usage.')", []any{newUsage, meaning}},
			{"INSERT INTO pvo.live_content_origin VALUES ($1, 'description', $1), ($1, 'description', $2)", []any{newUsage, meaning}},
		} {
			if _, err := tx.Exec(ctx, change.query, change.args...); err != nil {
				return err
			}
		}
		return nil
	}
	savepoint, err := m.tx.Begin(ctx)
	if err != nil {
		return err
	}
	bad := slices.Clone(targets)
	// Let the item append, then force the meaning append to reuse an existing
	// revision ID so PostgreSQL rejects the remainder of the write.
	bad[1].RevisionID = targets[0].PredecessorID
	_, appendErr := (MutationTx{savepoint}).recordAggregateRevisions(ctx, bad, changeSet, operation, now, func() error { return apply(savepoint) })
	if err := savepoint.Rollback(ctx); err != nil {
		return err
	}
	var conflict *pgconn.PgError
	if !errors.As(appendErr, &conflict) || conflict.Code != "23505" {
		return fmt.Errorf("expected duplicate revision failure, got %v", appendErr)
	}

	// Retry the fixture after rolling back. Predecessor comparison proves both
	// the live state and all old heads survived the failed batch.
	affected, err := m.recordAggregateRevisions(ctx, targets, changeSet, operation, now, func() error { return apply(m.tx) })
	if err != nil || len(affected) != len(targets) {
		return fmt.Errorf("atomic aggregate append: %d revisions, %v", len(affected), err)
	}
	for i, target := range targets {
		if affected[i] != (operations.Head{SubjectID: target.SubjectID, RevisionID: target.RevisionID}) {
			return errors.New("unexpected affected aggregate head")
		}
		var predecessor, recordedChangeSet string
		if err := m.tx.QueryRow(ctx, "SELECT COALESCE(predecessor_id::text, ''), change_set_id::text FROM pvo.revision WHERE id = $1", target.RevisionID).
			Scan(&predecessor, &recordedChangeSet); err != nil {
			return err
		}
		if predecessor != target.PredecessorID || recordedChangeSet != changeSet {
			return errors.New("aggregate revision did not share change set or preserve ancestry")
		}
	}
	never := func() error { return errors.New("apply ran with a stale predecessor") }
	if _, err := m.recordAggregateRevisions(ctx, targets[:1], testUUID(t), operation, now, never); !errors.Is(err, operations.ErrConflict) {
		return fmt.Errorf("stale aggregate revision: %v", err)
	}
	if _, err := m.tx.Exec(ctx, "SET CONSTRAINTS ALL IMMEDIATE"); err != nil {
		return err
	}
	t.Log("Aggregate revisions verified no-op and stale heads, a lineage-only edit, creation, and rollback after an earlier append.")
	return nil
}
