package persistence

import (
	"context"

	"github.com/jackc/pgx/v5"
	"pvo.local/backend/internal/history"
	"pvo.local/backend/internal/operations"
)

// ItemHistoryComponents reads a candidate snapshot within the caller's write
// transaction. The caller must establish authorization and subject eligibility.
func (m MutationTx) ItemHistoryComponents(ctx context.Context, id string) ([]history.Component, error) {
	if !operations.ValidID(id) {
		return nil, history.ErrInvalidItem
	}
	var item history.Item
	err := m.tx.QueryRow(ctx, `
		SELECT k.id::text, k.language_id::text, k.canonical_form_id::text, n.own_state, n.prior_state, k.notes,
		       ARRAY(SELECT t.type_id::text FROM pvo.item_type t WHERE t.item_id = k.id)
		FROM pvo.knowledge_item k
		JOIN pvo.knowledge_node n ON n.id = k.id
		JOIN pvo.identity i ON i.id = k.id AND i.kind = 'item' AND i.disposition = 'live'
		JOIN pvo.form f ON f.id = k.canonical_form_id AND f.item_id = k.id
		JOIN pvo.identity fi ON fi.id = f.id AND fi.kind = 'form' AND fi.disposition = 'live'
		WHERE k.id = $1`, id).
		Scan(&item.ID, &item.LanguageID, &item.CanonicalFormID, &item.OwnState, &item.PriorState, &item.Notes, &item.TypeIDs)
	if err != nil {
		return nil, err
	}
	rows, err := m.tx.Query(ctx, `
		SELECT c.id::text, c.item_id::text, c.original_text, c.occurrence_id::text, c.captured_at,
		       i.kind = 'capture' AND i.disposition = 'live'
		       AND (c.occurrence_id IS NULL OR COALESCE(o.kind = 'occurrence' AND o.disposition = 'live', false))
		FROM pvo.capture_record c
		JOIN pvo.identity i ON i.id = c.id
		LEFT JOIN pvo.identity o ON o.id = c.occurrence_id
		WHERE c.item_id = $1`, id)
	if err != nil {
		return nil, err
	}
	item.Captures, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (history.Capture, error) {
		var capture history.Capture
		var valid bool
		err := row.Scan(&capture.ID, &capture.ItemID, &capture.OriginalText, &capture.OccurrenceID, &capture.CapturedAt, &valid)
		if err == nil && !valid {
			err = history.ErrInvalidItem
		}
		return capture, err
	})
	if err != nil {
		return nil, err
	}
	rows, err = m.tx.Query(ctx, `
		SELECT r.id::text, r.capture_id::text, r.media_kind, r.locator, r.notes,
		       i.kind = 'media' AND i.disposition = 'live'
		FROM pvo.media_reference r
		JOIN pvo.capture_record c ON c.id = r.capture_id
		JOIN pvo.identity i ON i.id = r.id
		WHERE c.item_id = $1`, id)
	if err != nil {
		return nil, err
	}
	media, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (history.CaptureMedia, error) {
		var r history.CaptureMedia
		var valid bool
		err := row.Scan(&r.ID, &r.CaptureID, &r.Kind, &r.Locator, &r.Notes, &valid)
		if err == nil && !valid {
			err = history.ErrInvalidItem
		}
		return r, err
	})
	if err != nil {
		return nil, err
	}
	containers := []string{item.ID}
	captureIndex := make(map[string]int, len(item.Captures))
	for index, capture := range item.Captures {
		captureIndex[capture.ID] = index
		containers = append(containers, capture.ID)
	}
	for _, r := range media {
		containers = append(containers, r.ID)
	}
	origins, err := loadAggregateOrigins(ctx, m.tx, containers)
	if err != nil {
		return nil, err
	}
	item.NotesOrigins = origins[item.ID]["notes"]
	for index := range item.Captures {
		capture := &item.Captures[index]
		capture.OriginalOrigins = origins[capture.ID]["original_text"]
	}
	for _, r := range media {
		index, ok := captureIndex[r.CaptureID]
		if !ok {
			return nil, history.ErrInvalidItem
		}
		r.LocatorOrigins = origins[r.ID]["locator"]
		r.NotesOrigins = origins[r.ID]["notes"]
		item.Captures[index].Media = append(item.Captures[index].Media, r)
	}
	return history.ItemComponents(item)
}

// loadAggregateOrigins keeps field provenance separate from structural
// references. It fails closed instead of silently dropping erased origins.
func loadAggregateOrigins(ctx context.Context, tx pgx.Tx, containers []string) (map[string]map[string][]string, error) {
	rows, err := tx.Query(ctx, `
		SELECT l.container_id::text, l.component_key, l.origin_id::text,
		       COALESCE(i.disposition <> 'erased', false)
		FROM pvo.live_content_origin l
		LEFT JOIN pvo.identity i ON i.id = l.origin_id
		WHERE l.container_id = ANY(SELECT unnest($1::text[])::uuid)`, containers)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make(map[string]map[string][]string, len(containers))
	for rows.Next() {
		var record, field, origin string
		var retained bool
		if err := rows.Scan(&record, &field, &origin, &retained); err != nil {
			return nil, err
		}
		if !retained {
			return nil, history.ErrIncompleteHistory
		}
		if result[record] == nil {
			result[record] = map[string][]string{}
		}
		result[record][field] = append(result[record][field], origin)
	}
	return result, rows.Err()
}
