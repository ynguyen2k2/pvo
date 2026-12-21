package history

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"unicode/utf8"

	"pvo.local/backend/internal/operations"
)

var ErrInvalidProvenance = errors.New("invalid relationship or source snapshot or incomplete lineage")

type Relationship struct {
	ID, TypeID, SourceID, TargetID string
	ReviewNeeded                   bool
	Explanation                    *string
	ExplanationOrigins             []string
}

type Source struct {
	ID, Title            string
	Kind, Locator, Notes *string
	Origins              map[string][]string
}

type Occurrence struct {
	ID, SourceID, EndpointID           string
	Locator, ContextText, OriginalText *string
	Origins                            map[string][]string
	Media                              []OccurrenceMedia
}

type OccurrenceMedia struct {
	ID, OccurrenceID, Kind, Locator string
	Notes                           *string
	LocatorOrigins, NotesOrigins    []string
}

type contentField struct {
	key      string
	value    *string
	maxRunes int
	origins  []string
}

// RelationshipComponents retains endpoint IDs and the edge's own explanation.
// Endpoint compatibility, direction and graph constraints are checked by writers.
func RelationshipComponents(edge Relationship) ([]Component, error) {
	if !validDistinctIDs(edge.ID, edge.SourceID, edge.TargetID) || !operations.ValidID(edge.TypeID) {
		return nil, ErrInvalidProvenance
	}
	list := []Component{}
	for _, field := range []struct {
		key, value string
		origins    []string
	}{
		{"type", edge.TypeID, []string{edge.ID}},
		{"source", edge.SourceID, []string{edge.ID, edge.SourceID}},
		{"target", edge.TargetID, []string{edge.ID, edge.TargetID}},
	} {
		c, err := scalar(field.key, "relationship."+field.key+".v1", field.value, field.origins, edge.ID)
		if err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	review, err := json.Marshal(struct {
		Version int  `json:"version"`
		Value   bool `json:"value"`
	}{1, edge.ReviewNeeded})
	if err != nil {
		return nil, err
	}
	list = append(list, Component{Key: "review_needed", Kind: "relationship.review_needed.v1", Value: review, Origins: []string{edge.ID}})
	return appendProvenanceText(list, "relationship", "", []string{edge.ID}, contentField{"explanation", edge.Explanation, 65536, edge.ExplanationOrigins})
}

// SourceComponents retains only the source's own fields. Occurrences have
// independent revision heads.
func SourceComponents(source Source) ([]Component, error) {
	if !operations.ValidID(source.ID) || strings.TrimSpace(source.Title) == "" {
		return nil, ErrInvalidProvenance
	}
	return appendProvenanceText(nil, "source", "", []string{source.ID},
		contentField{"title", &source.Title, 65536, source.Origins["title"]},
		contentField{"source_kind", source.Kind, 128, source.Origins["source_kind"]},
		contentField{"locator", source.Locator, 4096, source.Origins["locator"]},
		contentField{"notes", source.Notes, 65536, source.Origins["notes"]})
}

// OccurrenceComponents retains source and endpoint references, the occurrence's
// own text, and its media. Capture-owned media has a separate owner.
func OccurrenceComponents(o Occurrence) ([]Component, error) {
	if !validDistinctIDs(o.ID, o.SourceID, o.EndpointID) {
		return nil, ErrInvalidProvenance
	}
	owned := []string{o.ID, o.SourceID}
	source, err := scalar("source", "occurrence.source.v1", o.SourceID, owned, owned...)
	if err != nil {
		return nil, err
	}
	endpoint, err := scalar("endpoint", "occurrence.endpoint.v1", o.EndpointID, []string{o.ID, o.SourceID, o.EndpointID}, owned...)
	if err != nil {
		return nil, err
	}
	components, err := appendProvenanceText([]Component{source, endpoint}, "occurrence", "", owned,
		contentField{"locator", o.Locator, 4096, o.Origins["locator"]},
		contentField{"context_text", o.ContextText, 65536, o.Origins["context_text"]},
		contentField{"original_text", o.OriginalText, 65536, o.Origins["original_text"]})
	if err != nil {
		return nil, err
	}
	media := slices.Clone(o.Media)
	slices.SortFunc(media, func(a, b OccurrenceMedia) int { return strings.Compare(a.ID, b.ID) })
	seen := map[string]bool{o.ID: true, o.SourceID: true, o.EndpointID: true}
	for _, m := range media {
		if !operations.ValidID(m.ID) || seen[m.ID] || m.OccurrenceID != o.ID {
			return nil, ErrInvalidProvenance
		}
		seen[m.ID] = true
		components, err = appendMediaComponents(components, "occurrence", o.ID, []string{o.SourceID, o.ID, m.ID}, mediaFields{
			id: m.ID, kind: m.Kind, locator: m.Locator, notes: m.Notes,
			locatorOrigins: m.LocatorOrigins, notesOrigins: m.NotesOrigins,
		})
		if err != nil {
			return nil, err
		}
	}
	return components, nil
}

func appendProvenanceText(components []Component, kind, prefix string, required []string, fields ...contentField) ([]Component, error) {
	for _, f := range fields {
		if f.value == nil {
			if len(f.origins) != 0 {
				return nil, ErrInvalidProvenance
			}
			continue
		}
		if utf8.RuneCountInString(*f.value) > f.maxRunes {
			return nil, ErrInvalidProvenance
		}
		c, err := scalar(prefix+f.key, kind+"."+f.key+".v1", *f.value, f.origins, required...)
		if err != nil {
			return nil, ErrInvalidProvenance
		}
		components = append(components, c)
	}
	return components, nil
}

func validDistinctIDs(ids ...string) bool {
	for i, id := range ids {
		if !operations.ValidID(id) || slices.Contains(ids[:i], id) {
			return false
		}
	}
	return true
}
