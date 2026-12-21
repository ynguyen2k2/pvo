package history

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"unicode/utf8"

	"pvo.local/backend/internal/operations"
)

var ErrInvalidClassificationValue = errors.New("invalid classification value snapshot or incomplete lineage")

// ClassificationValue carries the live data and field-level provenance needed to
// reproduce the approved seed format. Catalog identifiers are references and
// are not origins. Domain writes must validate vocabulary policy separately.
type ClassificationValue struct {
	ID, DimensionID, Label, Origin, Status string
	Definition                             *string
	Dialect                                bool
	LanguageIDs                            []string
	Origins                                map[string][]string
}

type classificationFieldV1 struct {
	Version int `json:"v"`
	Value   any `json:"value"`
}

func ClassificationValueComponents(v ClassificationValue) ([]Component, error) {
	if !operations.ValidID(v.ID) || !operations.ValidID(v.DimensionID) ||
		strings.TrimSpace(v.Label) == "" || !utf8.ValidString(v.Label) || strings.ContainsRune(v.Label, 0) ||
		utf8.RuneCountInString(v.Label) > 128 ||
		(v.Origin != "system" && v.Origin != "custom") {
		return nil, ErrInvalidClassificationValue
	}
	if v.Definition != nil && (!utf8.ValidString(*v.Definition) || strings.ContainsRune(*v.Definition, 0)) {
		return nil, ErrInvalidClassificationValue
	}
	switch v.Status {
	case "active":
		if v.Definition == nil || strings.TrimSpace(*v.Definition) == "" || (v.Dialect && len(v.LanguageIDs) == 0) {
			return nil, ErrInvalidClassificationValue
		}
	case "archived", "inactive":
	default:
		return nil, ErrInvalidClassificationValue
	}

	type field struct {
		key   string
		value any
	}
	fields := []field{
		{"dimension_id", v.DimensionID},
		{"label", v.Label},
		{"definition", v.Definition}, // Keep explicit null for undefined seeded values.
		{"origin", v.Origin},
		{"status", v.Status},
	}
	if len(v.LanguageIDs) != 0 {
		if !v.Dialect {
			return nil, ErrInvalidClassificationValue
		}
		languages := slices.Clone(v.LanguageIDs)
		slices.Sort(languages)
		for i, id := range languages {
			if !operations.ValidID(id) || (i > 0 && id == languages[i-1]) {
				return nil, ErrInvalidClassificationValue
			}
		}
		fields = append(fields, field{"dialect_languages", languages})
	}
	if len(v.Origins) != len(fields) {
		return nil, ErrInvalidClassificationValue
	}

	components := make([]Component, 0, len(fields))
	for _, field := range fields {
		origins, valid := componentOrigins(v.Origins[field.key], v.ID)
		if !valid {
			return nil, ErrInvalidClassificationValue
		}
		value, err := json.Marshal(classificationFieldV1{1, field.value})
		if err != nil {
			return nil, err
		}
		c := Component{Key: field.key, Kind: "field.v1", Value: value, Origins: origins}
		components = append(components, c)
	}
	return components, nil
}
