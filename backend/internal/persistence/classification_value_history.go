package persistence

import (
	"context"

	"pvo.local/backend/internal/history"
	"pvo.local/backend/internal/operations"
)

// classificationValueHistoryComponents reads a candidate vocabulary snapshot
// inside the caller's transaction. It does not authorize a vocabulary write.
func (m MutationTx) classificationValueHistoryComponents(ctx context.Context, id string) ([]history.Component, error) {
	if !operations.ValidID(id) {
		return nil, history.ErrInvalidClassificationValue
	}
	var value history.ClassificationValue
	err := m.tx.QueryRow(ctx, `
		SELECT v.id::text, v.dimension_id::text, v.label, v.definition, v.origin, v.status,
		       d.code = 'dialect',
		       ARRAY(SELECT language_id::text FROM pvo.dialect_language WHERE value_id = v.id)
		FROM pvo.classification_value v
		JOIN pvo.classification_dimension d ON d.id = v.dimension_id
		JOIN pvo.identity i ON i.id = v.id AND i.kind = 'value' AND i.disposition = 'live'
		WHERE v.id = $1`, id).
		Scan(&value.ID, &value.DimensionID, &value.Label, &value.Definition, &value.Origin, &value.Status,
			&value.Dialect, &value.LanguageIDs)
	if err != nil {
		return nil, err
	}
	origins, err := loadAggregateOrigins(ctx, m.tx, []string{id})
	if err != nil {
		return nil, err
	}
	value.Origins = origins[id]
	return history.ClassificationValueComponents(value)
}
