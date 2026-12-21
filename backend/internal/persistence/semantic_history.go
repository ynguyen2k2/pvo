package persistence

import (
	"context"

	"github.com/jackc/pgx/v5"
	"pvo.local/backend/internal/history"
	"pvo.local/backend/internal/operations"
)

// MeaningHistoryComponents and UsageHistoryComponents build owned snapshots
// from the mutation transaction. They do not authorize or persist revisions.
func (m MutationTx) MeaningHistoryComponents(ctx context.Context, id string) ([]history.Component, error) {
	if !operations.ValidID(id) {
		return nil, history.ErrInvalidSemantic
	}
	var meaning history.Meaning
	err := m.tx.QueryRow(ctx, `
		SELECT m.id::text, m.item_id::text, m.definition, m.pos, m.notes, n.own_state, n.prior_state
		FROM pvo.meaning m
		JOIN pvo.knowledge_node n ON n.id = m.id
		JOIN pvo.identity i ON i.id = m.id AND i.kind = 'meaning' AND i.disposition = 'live'
		JOIN pvo.identity owner ON owner.id = m.item_id AND owner.kind = 'item' AND owner.disposition = 'live'
		WHERE m.id = $1`, id).
		Scan(&meaning.ID, &meaning.ItemID, &meaning.Definition, &meaning.POS, &meaning.Notes, &meaning.OwnState, &meaning.PriorState)
	if err != nil {
		return nil, err
	}
	origins, err := loadContextHistory(ctx, m.tx, meaning.ID, &meaning.ContextHistory)
	if err != nil {
		return nil, err
	}
	meaning.DefinitionOrigins = origins["definition"]
	meaning.NotesOrigins = origins["notes"]
	return history.MeaningComponents(meaning)
}

func (m MutationTx) UsageHistoryComponents(ctx context.Context, id string) ([]history.Component, error) {
	if !operations.ValidID(id) {
		return nil, history.ErrInvalidSemantic
	}
	var usage history.Usage
	err := m.tx.QueryRow(ctx, `
		SELECT u.id::text, u.meaning_id::text, u.description, u.notes, n.own_state, n.prior_state
		FROM pvo.usage u
		JOIN pvo.knowledge_node n ON n.id = u.id
		JOIN pvo.identity i ON i.id = u.id AND i.kind = 'usage' AND i.disposition = 'live'
		JOIN pvo.identity owner ON owner.id = u.meaning_id AND owner.kind = 'meaning' AND owner.disposition = 'live'
		WHERE u.id = $1`, id).
		Scan(&usage.ID, &usage.MeaningID, &usage.Description, &usage.Notes, &usage.OwnState, &usage.PriorState)
	if err != nil {
		return nil, err
	}
	origins, err := loadContextHistory(ctx, m.tx, usage.ID, &usage.ContextHistory)
	if err != nil {
		return nil, err
	}
	usage.DescriptionOrigins = origins["description"]
	usage.NotesOrigins = origins["notes"]
	return history.UsageComponents(usage)
}

func loadContextHistory(ctx context.Context, tx pgx.Tx, id string, snapshot *history.ContextHistory) (map[string][]string, error) {
	assignments, err := loadHistoryAssignments(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	snapshot.Assignments = assignments
	rows, err := tx.Query(ctx, `
		SELECT f.id::text, f.context_id::text, f.text, f.occurrence_id::text,
		       i.kind = 'fragment' AND i.disposition = 'live'
		       AND (f.occurrence_id IS NULL OR COALESCE(o.kind = 'occurrence' AND o.disposition = 'live', false))
		FROM pvo.example_fragment f
		JOIN pvo.identity i ON i.id = f.id
		LEFT JOIN pvo.identity o ON o.id = f.occurrence_id
		WHERE f.context_id = $1`, id)
	if err != nil {
		return nil, err
	}
	snapshot.Fragments, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (history.Fragment, error) {
		var fragment history.Fragment
		var valid bool
		err := row.Scan(&fragment.ID, &fragment.ContextID, &fragment.Text, &fragment.OccurrenceID, &valid)
		if err == nil && !valid {
			err = history.ErrInvalidSemantic
		}
		return fragment, err
	})
	if err != nil {
		return nil, err
	}
	containers := []string{id}
	for _, fragment := range snapshot.Fragments {
		containers = append(containers, fragment.ID)
	}
	origins, err := loadAggregateOrigins(ctx, tx, containers)
	if err != nil {
		return nil, err
	}
	for index := range snapshot.Fragments {
		fragment := &snapshot.Fragments[index]
		fragment.TextOrigins = origins[fragment.ID]["text"]
	}
	return origins[id], nil
}

func loadHistoryAssignments(ctx context.Context, tx pgx.Tx, id string) ([]history.Assignment, error) {
	rows, err := tx.Query(ctx, `
		SELECT d.id::text, COALESCE(a.state, ''), d.usage_inherits, COALESCE(d.max_values, 0),
		       ARRAY(SELECT v.id::text FROM pvo.assignment_value av
		             JOIN pvo.classification_value v ON v.id = av.value_id
		             WHERE av.context_id = $1 AND v.dimension_id = d.id),
		       NOT EXISTS (
		           SELECT 1 FROM pvo.assignment_value av
		           JOIN pvo.classification_value v ON v.id = av.value_id
		           JOIN pvo.identity i ON i.id = v.id
		           WHERE av.context_id = $1 AND v.dimension_id = d.id
		             AND (i.kind <> 'value' OR i.disposition <> 'live'))
		FROM pvo.classification_dimension d
		LEFT JOIN pvo.classification_assignment a ON a.dimension_id = d.id AND a.context_id = $1
		WHERE a.context_id IS NOT NULL OR EXISTS (
		    SELECT 1 FROM pvo.assignment_value av
		    JOIN pvo.classification_value v ON v.id = av.value_id
		    WHERE av.context_id = $1 AND v.dimension_id = d.id)`, id)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (history.Assignment, error) {
		var assignment history.Assignment
		var inherits, valuesLive bool
		var maximum int
		err := row.Scan(&assignment.DimensionID, &assignment.State, &inherits, &maximum, &assignment.ValueIDs, &valuesLive)
		if err == nil && (!valuesLive || (assignment.State == "inherited" && !inherits) ||
			(maximum > 0 && len(assignment.ValueIDs) > maximum)) {
			err = history.ErrInvalidSemantic
		}
		return assignment, err
	})
}
