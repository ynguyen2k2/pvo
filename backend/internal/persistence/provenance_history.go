package persistence

import (
	"context"

	"github.com/jackc/pgx/v5"
	"pvo.local/backend/internal/history"
	"pvo.local/backend/internal/operations"
)

// These transaction-bound readers prepare snapshots. Use cases remain
// responsible for authorization, lifecycle rules and final domain validation.
func (m MutationTx) relationshipHistoryComponents(ctx context.Context, id string) ([]history.Component, error) {
	if !operations.ValidID(id) {
		return nil, history.ErrInvalidProvenance
	}
	var edge history.Relationship
	err := m.tx.QueryRow(ctx, `
		SELECT r.id::text, r.type_id::text, r.source_id::text, r.target_id::text, r.review_needed, r.explanation
		FROM pvo.linguistic_relationship r
		JOIN pvo.identity i ON i.id = r.id AND i.kind = 'relationship' AND i.disposition = 'live'
		JOIN pvo.identity s ON s.id = r.source_id AND s.kind IN ('item', 'meaning', 'usage') AND s.disposition = 'live'
		JOIN pvo.identity t ON t.id = r.target_id AND t.kind IN ('item', 'meaning', 'usage') AND t.disposition = 'live'
		WHERE r.id = $1`, id).Scan(&edge.ID, &edge.TypeID, &edge.SourceID, &edge.TargetID, &edge.ReviewNeeded, &edge.Explanation)
	if err != nil {
		return nil, err
	}
	origins, err := loadAggregateOrigins(ctx, m.tx, []string{id})
	if err != nil {
		return nil, err
	}
	edge.ExplanationOrigins = origins[id]["explanation"]
	return history.RelationshipComponents(edge)
}

func (m MutationTx) sourceHistoryComponents(ctx context.Context, id string) ([]history.Component, error) {
	if !operations.ValidID(id) {
		return nil, history.ErrInvalidProvenance
	}
	var source history.Source
	err := m.tx.QueryRow(ctx, `
		SELECT s.id::text, s.title, s.source_kind, s.locator, s.notes
		FROM pvo.source s
		JOIN pvo.identity i ON i.id = s.id AND i.kind = 'source' AND i.disposition = 'live'
		WHERE s.id = $1`, id).Scan(&source.ID, &source.Title, &source.Kind, &source.Locator, &source.Notes)
	if err != nil {
		return nil, err
	}
	origins, err := loadAggregateOrigins(ctx, m.tx, []string{id})
	if err != nil {
		return nil, err
	}
	source.Origins = origins[id]
	return history.SourceComponents(source)
}

func (m MutationTx) occurrenceHistoryComponents(ctx context.Context, id string) ([]history.Component, error) {
	if !operations.ValidID(id) {
		return nil, history.ErrInvalidProvenance
	}
	var occurrence history.Occurrence
	err := m.tx.QueryRow(ctx, `
		SELECT o.id::text, o.source_id::text, o.endpoint_id::text, o.locator, o.context_text, o.original_text
		FROM pvo.source_occurrence o
		JOIN pvo.identity i ON i.id = o.id AND i.kind = 'occurrence' AND i.disposition = 'live'
		JOIN pvo.identity s ON s.id = o.source_id AND s.kind = 'source' AND s.disposition = 'live'
		JOIN pvo.identity e ON e.id = o.endpoint_id AND e.kind IN ('item', 'meaning', 'usage') AND e.disposition = 'live'
		WHERE o.id = $1`, id).Scan(&occurrence.ID, &occurrence.SourceID, &occurrence.EndpointID,
		&occurrence.Locator, &occurrence.ContextText, &occurrence.OriginalText)
	if err != nil {
		return nil, err
	}
	rows, err := m.tx.Query(ctx, `
		SELECT r.id::text, r.occurrence_id::text, r.media_kind, r.locator, r.notes,
		       i.kind = 'media' AND i.disposition = 'live' AND r.capture_id IS NULL
		FROM pvo.media_reference r JOIN pvo.identity i ON i.id = r.id
		WHERE r.occurrence_id = $1`, id)
	if err != nil {
		return nil, err
	}
	occurrence.Media, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (history.OccurrenceMedia, error) {
		var item history.OccurrenceMedia
		var eligible bool
		err := row.Scan(&item.ID, &item.OccurrenceID, &item.Kind, &item.Locator, &item.Notes, &eligible)
		if err == nil && !eligible {
			err = history.ErrInvalidProvenance
		}
		return item, err
	})
	if err != nil {
		return nil, err
	}
	containers := make([]string, 1, 1+len(occurrence.Media))
	containers[0] = id
	for _, media := range occurrence.Media {
		containers = append(containers, media.ID)
	}
	origins, err := loadAggregateOrigins(ctx, m.tx, containers)
	if err != nil {
		return nil, err
	}
	occurrence.Origins = origins[id]
	for i := range occurrence.Media {
		media := &occurrence.Media[i]
		media.LocatorOrigins = origins[media.ID]["locator"]
		media.NotesOrigins = origins[media.ID]["notes"]
	}
	return history.OccurrenceComponents(occurrence)
}
