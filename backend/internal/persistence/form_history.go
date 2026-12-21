package persistence

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"pvo.local/backend/internal/history"
	"pvo.local/backend/internal/operations"
)

// RecordFormHistory is only available on the transaction-scoped MutationTx.
// The use case must call this after writing live form and origin rows, before
// its final invariant validation and receipt. Any error must abort the callback.
// Not wired to any HTTP route. Raw SQL adapter pending sqlc generation.
func (m MutationTx) RecordFormHistory(ctx context.Context, subject, expectedHead, revision, changeSet, operation string, atTime time.Time) (*history.FormRevision, error) {
	return history.RecordForm(ctx, formHistoryStore{m.tx}, subject, expectedHead, revision, changeSet, operation, atTime)
}

type formHistoryStore struct{ tx pgx.Tx }

func (s formHistoryStore) LoadLiveForm(ctx context.Context, subject string) (history.Form, error) {
	var f history.Form
	err := s.tx.QueryRow(ctx, `SELECT f.id::text,f.item_id::text,f.text FROM pvo.form f JOIN pvo.identity i ON i.id=f.id JOIN pvo.identity o ON o.id=f.item_id WHERE f.id=$1::uuid AND i.kind='form' AND i.disposition='live' AND o.kind='item' AND o.disposition='live'`, subject).Scan(&f.ID, &f.ItemID, &f.Text)
	if err != nil {
		return f, err
	}
	rows, err := s.tx.Query(ctx, `SELECT l.origin_id::text,i.disposition FROM pvo.live_content_origin l JOIN pvo.identity i ON i.id=l.origin_id WHERE l.container_id=$1::uuid AND l.component_key='text' ORDER BY l.origin_id`, subject)
	if err != nil {
		return f, err
	}
	defer rows.Close()
	for rows.Next() {
		var id, state string
		if err = rows.Scan(&id, &state); err != nil {
			return f, err
		}
		if state == "erased" {
			return f, history.ErrIncompleteHistory
		}
		f.Origins = append(f.Origins, id)
	}
	return f, rows.Err()
}

func (s formHistoryStore) LoadFormHead(ctx context.Context, subject string) (*history.FormHead, error) {
	return loadRevisionHead(ctx, s.tx, subject)
}

func loadRevisionHead(ctx context.Context, tx pgx.Tx, subject string) (*history.RevisionHead, error) {
	h := &history.RevisionHead{}
	err := tx.QueryRow(ctx, `SELECT h.revision_id::text,r.retention FROM pvo.revision_head h JOIN pvo.revision r ON r.id=h.revision_id AND r.subject_id=h.subject_id WHERE h.subject_id=$1::uuid`, subject).Scan(&h.ID, &h.Retention)
	if errors.Is(err, pgx.ErrNoRows) {
		// A missing head is only eligible for creation when no historical
		// revision or dangling head exists for this subject.
		var exists bool
		if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pvo.revision WHERE subject_id=$1::uuid) OR EXISTS(SELECT 1 FROM pvo.revision_head WHERE subject_id=$1::uuid)`, subject).Scan(&exists); err != nil {
			return nil, err
		}
		if exists {
			return nil, history.ErrIncompleteHistory
		}
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	rows, err := tx.Query(ctx, `SELECT component_key,component_kind,component_state,retained_value FROM pvo.revision_component WHERE revision_id=$1::uuid ORDER BY component_key`, h.ID)
	if err != nil {
		return nil, err
	}
	byKey := make(map[string]int)
	for rows.Next() {
		var c history.Component
		var state string
		if err = rows.Scan(&c.Key, &c.Kind, &state, &c.Value); err != nil {
			rows.Close()
			return nil, err
		}
		if state != "retained" {
			rows.Close()
			return nil, history.ErrIncompleteHistory
		}
		byKey[c.Key] = len(h.Components)
		h.Components = append(h.Components, c)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, err
	}
	// A pgx connection cannot run another query while its rows are open.
	origins, err := tx.Query(ctx, `SELECT o.component_key,o.origin_id::text,i.disposition FROM pvo.revision_component_origin o JOIN pvo.identity i ON i.id=o.origin_id WHERE o.revision_id=$1::uuid ORDER BY o.component_key,o.origin_id`, h.ID)
	if err != nil {
		return nil, err
	}
	defer origins.Close()
	for origins.Next() {
		var key, id, state string
		if err = origins.Scan(&key, &id, &state); err != nil {
			return nil, err
		}
		if state == "erased" {
			return nil, history.ErrIncompleteHistory
		}
		i, found := byKey[key]
		if !found {
			return nil, history.ErrIncompleteHistory
		}
		h.Components[i].Origins = append(h.Components[i].Origins, id)
	}
	if err = origins.Err(); err != nil {
		return nil, err
	}
	return h, nil
}

func (s formHistoryStore) AppendFormRevision(ctx context.Context, operation string, p history.FormRevision) error {
	return appendRevision(ctx, s.tx, operation, p)
}

func appendRevision(ctx context.Context, tx pgx.Tx, operation string, p history.Revision) error {
	// Several subjects may share one change set, but operation and time must agree.
	// PostgreSQL stores timestamp precision in microseconds.
	_, err := tx.Exec(ctx, `INSERT INTO pvo.change_set(id,operation_kind,committed_at) VALUES($1::uuid,$2,$3) ON CONFLICT(id) DO NOTHING`, p.ChangeSetID, operation, p.RecordedAt)
	if err != nil {
		return err
	}
	var same bool
	err = tx.QueryRow(ctx, `SELECT operation_kind=$2 AND committed_at=$3::timestamptz FROM pvo.change_set WHERE id=$1::uuid`, p.ChangeSetID, operation, p.RecordedAt).Scan(&same)
	if err != nil {
		return err
	}
	if !same {
		return history.ErrIncompleteHistory
	}
	_, err = tx.Exec(ctx, `INSERT INTO pvo.revision(id,subject_id,predecessor_id,change_set_id,recorded_at,retention) VALUES($1::uuid,$2::uuid,NULLIF($3::text,'')::uuid,$4::uuid,$5,'complete')`, p.ID, p.SubjectID, p.PredecessorID, p.ChangeSetID, p.RecordedAt)
	if err != nil {
		return err
	}
	for _, c := range p.Components {
		_, err = tx.Exec(ctx, `INSERT INTO pvo.revision_component(revision_id,component_key,component_kind,component_state,retained_value) VALUES($1::uuid,$2,$3,'retained',$4::jsonb)`, p.ID, c.Key, c.Kind, string(c.Value))
		if err != nil {
			return err
		}
		for _, id := range c.Origins {
			tag, e := tx.Exec(ctx, `INSERT INTO pvo.revision_component_origin(revision_id,component_key,origin_id) SELECT $1::uuid,$2,id FROM pvo.identity WHERE id=$3::uuid AND disposition<>'erased'`, p.ID, c.Key, id)
			if e != nil {
				return e
			}
			if tag.RowsAffected() != 1 {
				return history.ErrIncompleteHistory
			}
		}
	}
	var n int64
	if p.PredecessorID == "" {
		tag, e := tx.Exec(ctx, `INSERT INTO pvo.revision_head(subject_id,revision_id) VALUES($1::uuid,$2::uuid) ON CONFLICT(subject_id) DO NOTHING`, p.SubjectID, p.ID)
		err = e
		n = tag.RowsAffected()
	} else {
		tag, e := tx.Exec(ctx, `UPDATE pvo.revision_head SET revision_id=$2::uuid WHERE subject_id=$1::uuid AND revision_id=$3::uuid`, p.SubjectID, p.ID, p.PredecessorID)
		err = e
		n = tag.RowsAffected()
	}
	if err != nil {
		return err
	}
	if n != 1 {
		return fmt.Errorf("revision head changed: %w", operations.ErrConflict)
	}
	return nil
}
