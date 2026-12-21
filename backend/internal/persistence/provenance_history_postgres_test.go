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

func checkRelationshipAndSourceHistory(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	const (
		source             = "20000000-0000-4000-8000-000000000007"
		occurrence         = "20000000-0000-4000-8000-000000000008"
		relationship       = "20000000-0000-4000-8000-000000000012"
		sourceEndpoint     = "20000000-0000-4000-8000-000000000001"
		occurrenceEndpoint = "20000000-0000-4000-8000-000000000003"
		captureMedia       = "20000000-0000-4000-8000-000000000010"
		contextText        = " Synthetic café\r\n context. "
	)
	media := testUUID(t)
	rollback := errors.New("rollback provenance history fixture")
	err := Write(ctx, pool, func(tx pgx.Tx) error {
		for _, stmt := range []struct {
			sql  string
			args []any
		}{
			{"UPDATE pvo.linguistic_relationship SET explanation = 'synthetic explanation', review_needed = true WHERE id = $1", []any{relationship}},
			{"UPDATE pvo.source SET source_kind = 'book', notes = '' WHERE id = $1", []any{source}},
			{"UPDATE pvo.source_occurrence SET context_text = $2 WHERE id = $1", []any{occurrence, contextText}},
			{"INSERT INTO pvo.identity VALUES ($1, 'media', 'live')", []any{media}},
			{"INSERT INTO pvo.media_reference (id, occurrence_id, media_kind, locator) VALUES ($1, $2, 'image', 'synthetic-media')", []any{media, occurrence}},
			{"INSERT INTO pvo.live_content_origin VALUES ($1, 'explanation', $1)", []any{relationship}},
			{"INSERT INTO pvo.live_content_origin VALUES ($1, 'title', $1), ($1, 'source_kind', $1), ($1, 'notes', $1)", []any{source}},
			{`INSERT INTO pvo.live_content_origin VALUES
				($1, 'original_text', $1), ($1, 'original_text', $2),
				($1, 'context_text', $1), ($1, 'context_text', $2), ($1, 'context_text', $3)`, []any{occurrence, source, occurrenceEndpoint}},
			{"INSERT INTO pvo.live_content_origin VALUES ($1, 'locator', $1), ($1, 'locator', $2), ($1, 'locator', $3)", []any{media, occurrence, source}},
		} {
			if _, err := tx.Exec(ctx, stmt.sql, stmt.args...); err != nil {
				return err
			}
		}
		m := MutationTx{tx}
		edge, err := m.relationshipHistoryComponents(ctx, relationship)
		if err != nil {
			return err
		}
		sourceFields, err := m.sourceHistoryComponents(ctx, source)
		if err != nil {
			return err
		}
		occurrenceFields, err := m.occurrenceHistoryComponents(ctx, occurrence)
		if err != nil {
			return err
		}

		// Exact contents and count rule out nested independent data, capture-owned
		// media and fabricated replacement values for absent optional fields.
		if len(edge) != 5 || len(sourceFields) != 3 || len(occurrenceFields) != 7 {
			return fmt.Errorf("unexpected component counts: %d / %d / %d", len(edge), len(sourceFields), len(occurrenceFields))
		}
		for _, component := range occurrenceFields {
			if strings.Contains(component.Key, captureMedia) {
				return errors.New("occurrence included capture-owned media")
			}
		}
		for _, tc := range []struct {
			set             []history.Component
			key, kind, text string
			origins         []string
		}{
			{edge, "source", "relationship.source.v1", sourceEndpoint, []string{relationship, sourceEndpoint}},
			{edge, "explanation", "relationship.explanation.v1", "synthetic explanation", []string{relationship}},
			{sourceFields, "title", "source.title.v1", "Synthetic source", []string{source}},
			{sourceFields, "notes", "source.notes.v1", "", []string{source}},
			{occurrenceFields, "source", "occurrence.source.v1", source, []string{source, occurrence}},
			{occurrenceFields, "context_text", "occurrence.context_text.v1", contextText, []string{source, occurrence, occurrenceEndpoint}},
			{occurrenceFields, "original_text", "occurrence.original_text.v1", "Synthetic occurrence.", []string{source, occurrence}},
			{occurrenceFields, "media:" + media + ":occurrence", "media.occurrence.v1", occurrence, []string{source, occurrence, media}},
			{occurrenceFields, "media:" + media + ":locator", "media.locator.v1", "synthetic-media", []string{source, occurrence, media}},
		} {
			index := slices.IndexFunc(tc.set, func(c history.Component) bool { return c.Key == tc.key })
			if index < 0 {
				return fmt.Errorf("missing component %s", tc.key)
			}
			c := tc.set[index]
			slices.Sort(tc.origins)
			var payload struct {
				Version int
				Text    string
			}
			if err := json.Unmarshal(c.Value, &payload); err != nil || payload.Version != 1 || payload.Text != tc.text ||
				c.Kind != tc.kind || !slices.Equal(c.Origins, tc.origins) {
				return fmt.Errorf("incorrect payload, kind or lineage for %s", tc.key)
			}
		}
		index := slices.IndexFunc(edge, func(c history.Component) bool { return c.Key == "review_needed" })
		var review struct {
			Version int
			Value   bool
		}
		if index < 0 || json.Unmarshal(edge[index].Value, &review) != nil || !review.Value || review.Version != 1 {
			return errors.New("relationship review flag did not retain its boolean value")
		}

		// Round-trip the codecs through the existing PostgreSQL history store.
		var now time.Time
		if err := tx.QueryRow(ctx, "SELECT clock_timestamp()").Scan(&now); err != nil {
			return err
		}
		changeSet := testUUID(t)
		var targets []aggregateRevisionTarget
		for _, fixture := range []struct {
			id, kind string
			fields   []history.Component
		}{{relationship, "relationship", edge}, {source, "source", sourceFields}, {occurrence, "occurrence", occurrenceFields}} {
			predecessor, err := loadRevisionHead(ctx, tx, fixture.id)
			if err != nil {
				return err
			}
			if predecessor == nil || predecessor.Retention != "marker" {
				return errors.New("expected a marker fixture before round-trip")
			}
			id := testUUID(t)
			if err := appendRevision(ctx, tx, "synthetic_provenance_roundtrip", history.Revision{
				ID: id, SubjectID: fixture.id, PredecessorID: predecessor.ID,
				ChangeSetID: changeSet, RecordedAt: now, Components: fixture.fields,
			}); err != nil {
				return err
			}
			stored, err := loadRevisionHead(ctx, tx, fixture.id)
			if err != nil {
				return err
			}
			if !matchesAggregateHead(stored, id, fixture.fields) {
				return errors.New("stored provenance snapshot differs from typed components")
			}
			targets = append(targets, aggregateRevisionTarget{
				Kind: fixture.kind, SubjectID: fixture.id, PredecessorID: id, RevisionID: testUUID(t),
			})
		}
		if err := checkAdditionalRevisionWriters(t, ctx, m, now, targets); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "SET CONSTRAINTS ALL IMMEDIATE"); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "DELETE FROM pvo.live_content_origin WHERE container_id = $1 AND component_key = 'locator' AND origin_id = $2", media, source); err != nil {
			return err
		}
		if _, err := m.occurrenceHistoryComponents(ctx, occurrence); !errors.Is(err, history.ErrInvalidProvenance) {
			return fmt.Errorf("occurrence media missing owner lineage should fail: %v", err)
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatalf("relationship and source revision verification: %v", err)
	}
	t.Log("PostgreSQL round-tripped relationship, source and occurrence history with exact text, independent references and occurrence-owned media.")
}

func checkAdditionalRevisionWriters(t *testing.T, ctx context.Context, m MutationTx, now time.Time, targets []aggregateRevisionTarget) error {
	t.Helper()
	const (
		operation = "synthetic_provenance_write"
		form      = "20000000-0000-4000-8000-000000000005"
	)
	formHead, err := loadRevisionHead(ctx, m.tx, form)
	if err != nil || formHead == nil {
		return fmt.Errorf("load complete form fixture: %v", err)
	}
	value := aggregateRevisionTarget{Kind: "value", SubjectID: testUUID(t), RevisionID: testUUID(t)}
	created, err := m.recordAggregateRevisions(ctx, []aggregateRevisionTarget{value}, testUUID(t), operation, now, func() error {
		if _, err := m.tx.Exec(ctx, "INSERT INTO pvo.identity VALUES ($1, 'value', 'live')", value.SubjectID); err != nil {
			return err
		}
		if _, err := m.tx.Exec(ctx, `
			INSERT INTO pvo.classification_value (id, dimension_id, label, definition, origin, status)
			SELECT $1, id, 'Synthetic Topic', 'Synthetic definition', 'custom', 'active'
			FROM pvo.classification_dimension WHERE code = 'topic'`, value.SubjectID); err != nil {
			return err
		}
		_, err := m.tx.Exec(ctx, `
			INSERT INTO pvo.live_content_origin
			SELECT $1::uuid, field, $1::uuid
			FROM unnest(ARRAY['dimension_id', 'label', 'definition', 'origin', 'status']) AS f(field)`, value.SubjectID)
		return err
	})
	if err != nil || len(created) != 1 || created[0].RevisionID != value.RevisionID {
		return fmt.Errorf("create typed custom classification value: %v", err)
	}
	value.PredecessorID, value.RevisionID = value.RevisionID, testUUID(t)
	targets = append(targets, value, aggregateRevisionTarget{"form", form, formHead.ID, testUUID(t)})

	noOpChange := testUUID(t)
	if affected, err := m.recordAggregateRevisions(ctx, targets, noOpChange, operation, now, func() error { return nil }); err != nil || len(affected) != 0 {
		return fmt.Errorf("unchanged revision batch: %v", err)
	}
	var exists bool
	if err := m.tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM pvo.change_set WHERE id = $1)", noOpChange).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return errors.New("unchanged revision batch created a change set")
	}

	never := func() error { return errors.New("mutation applied despite an invalid predecessor") }
	for _, target := range targets {
		target.PredecessorID = testUUID(t)
		if _, err := m.recordAggregateRevisions(ctx, []aggregateRevisionTarget{target}, testUUID(t), operation, now, never); !errors.Is(err, operations.ErrConflict) {
			return fmt.Errorf("stale %s predecessor: %v", target.Kind, err)
		}
	}
	// An existing head ID does not establish that the stored contents or
	// provenance represent current state.
	stored, err := m.tx.Begin(ctx)
	if err != nil {
		return err
	}
	if _, err := stored.Exec(ctx, `
		UPDATE pvo.revision_component SET retained_value = jsonb_build_object('version',1,'text','mismatch')
		WHERE revision_id = $1 AND component_key = 'title'`, targets[1].PredecessorID); err != nil {
		return err
	}
	_, mismatch := (MutationTx{stored}).recordAggregateRevisions(ctx, targets, testUUID(t), operation, now, never)
	if err := stored.Rollback(ctx); err != nil {
		return err
	}
	if !errors.Is(mismatch, history.ErrIncompleteHistory) {
		return fmt.Errorf("divergent complete predecessor: %v", mismatch)
	}

	apply := func(tx pgx.Tx) error {
		for i, q := range []string{
			"UPDATE pvo.linguistic_relationship SET explanation = 'Changed synthetic explanation' WHERE id = $1",
			"UPDATE pvo.source SET title = 'Changed synthetic title' WHERE id = $1",
			"UPDATE pvo.source_occurrence SET context_text = 'Changed synthetic context' WHERE id = $1",
			"UPDATE pvo.classification_value SET definition = 'Changed synthetic definition' WHERE id = $1",
		} {
			if _, err := tx.Exec(ctx, q, targets[i].SubjectID); err != nil {
				return err
			}
		}
		return nil
	}
	failed, err := m.tx.Begin(ctx)
	if err != nil {
		return err
	}
	bad := slices.Clone(targets)
	bad[3].RevisionID = targets[0].PredecessorID
	changeSet := testUUID(t)
	_, appendErr := (MutationTx{failed}).recordAggregateRevisions(ctx, bad, changeSet, operation, now, func() error { return apply(failed) })
	if err := failed.Rollback(ctx); err != nil {
		return err
	}
	var pgErr *pgconn.PgError
	if !errors.As(appendErr, &pgErr) || pgErr.Code != "23505" {
		return fmt.Errorf("expected rollback after earlier typed appends: %v", appendErr)
	}
	// The same write can now succeed only if all predecessors and live
	// snapshots still agree after rollback. The unchanged form keeps its head.
	affected, err := m.recordAggregateRevisions(ctx, targets, changeSet, operation, now, func() error { return apply(m.tx) })
	if err != nil || len(affected) != 4 {
		return fmt.Errorf("retry grouped revision batch: %v", err)
	}
	for i, head := range affected {
		target := targets[i]
		if head.SubjectID != target.SubjectID || head.RevisionID != target.RevisionID {
			return errors.New("unexpected affected head in revision batch")
		}
		var predecessor, group string
		if err := m.tx.QueryRow(ctx, "SELECT predecessor_id::text, change_set_id::text FROM pvo.revision WHERE id = $1", head.RevisionID).
			Scan(&predecessor, &group); err != nil {
			return err
		}
		if predecessor != target.PredecessorID || group != changeSet {
			return errors.New("grouped revisions lost predecessor or change set")
		}
	}
	t.Log("The shared recorder verified no-op, stale and divergent heads, rollback and grouped retry across relationship, source, occurrence, classification value and form fixtures.")
	return nil
}
