package history

import (
	"slices"
	"strings"
	"unicode/utf8"

	"pvo.local/backend/internal/operations"
)

// ContextHistory describes the stored own state of a meaning or usage.
// Assignments are stored selections, never effective inherited results.
type ContextHistory struct {
	OwnState    string
	PriorState  *string
	Assignments []Assignment
	Fragments   []Fragment
}

type Assignment struct {
	DimensionID string
	State       string
	ValueIDs    []string
}

type Fragment struct {
	ID, ContextID, Text string
	OccurrenceID        *string
	TextOrigins         []string
}

func validNodeState(state string, prior *string) bool {
	switch state {
	case "active", "archived":
		return prior == nil
	case "soft_deleted":
		return prior != nil && (*prior == "active" || *prior == "archived")
	default:
		return false
	}
}

func appendContextHistory(components []Component, kind, subject string, snapshot ContextHistory, allowInheritance bool) ([]Component, error) {
	if !validNodeState(snapshot.OwnState, snapshot.PriorState) {
		return nil, ErrInvalidSemantic
	}
	state, err := scalar("own_state", kind+".own_state.v1", snapshot.OwnState, []string{subject}, subject)
	if err != nil {
		return nil, err
	}
	components = append(components, state)
	if snapshot.PriorState != nil {
		prior, err := scalar("prior_state", kind+".prior_state.v1", *snapshot.PriorState, []string{subject}, subject)
		if err != nil {
			return nil, err
		}
		components = append(components, prior)
	}
	components, err = appendAssignments(components, subject, snapshot.Assignments, allowInheritance)
	if err != nil {
		return nil, err
	}
	return appendFragments(components, subject, snapshot.Fragments)
}

// The adapter must separately verify the dimension membership, catalog rules,
// inheritance policy and language compatibility against the live catalog.
func appendAssignments(components []Component, subject string, input []Assignment, allowInheritance bool) ([]Component, error) {
	assignments := slices.Clone(input)
	slices.SortFunc(assignments, func(a, b Assignment) int { return strings.Compare(a.DimensionID, b.DimensionID) })
	seenValues := map[string]bool{}
	for index, a := range assignments {
		if !operations.ValidID(a.DimensionID) || (index > 0 && a.DimensionID == assignments[index-1].DimensionID) ||
			(a.State == "explicit") != (len(a.ValueIDs) > 0) {
			return nil, ErrInvalidSemantic
		}
		switch a.State {
		case "explicit", "unspecified":
		case "inherited":
			if !allowInheritance {
				return nil, ErrInvalidSemantic
			}
		default:
			return nil, ErrInvalidSemantic
		}
		key := "assignment:" + a.DimensionID + ":"
		state, err := scalar(key+"state", "assignment.state.v1", a.State, []string{subject}, subject)
		if err != nil {
			return nil, err
		}
		components = append(components, state)
		values := slices.Clone(a.ValueIDs)
		slices.Sort(values)
		for _, id := range values {
			if !operations.ValidID(id) || seenValues[id] {
				return nil, ErrInvalidSemantic
			}
			seenValues[id] = true
			// Values are identity-backed references. Dimensions are catalog keys.
			value, err := scalar(key+"value:"+id, "assignment.value.v1", id, []string{subject, id}, subject)
			if err != nil {
				return nil, err
			}
			components = append(components, value)
		}
	}
	return components, nil
}

func appendFragments(components []Component, subject string, input []Fragment) ([]Component, error) {
	fragments := slices.Clone(input)
	slices.SortFunc(fragments, func(a, b Fragment) int { return strings.Compare(a.ID, b.ID) })
	seen := map[string]bool{subject: true}
	for _, f := range fragments {
		if !operations.ValidID(f.ID) || seen[f.ID] || f.ContextID != subject {
			return nil, ErrInvalidSemantic
		}
		seen[f.ID] = true
	}
	for _, f := range fragments {
		if strings.TrimSpace(f.Text) == "" || utf8.RuneCountInString(f.Text) > 65536 {
			return nil, ErrInvalidSemantic
		}
		owned := []string{subject, f.ID}
		key := "fragment:" + f.ID + ":"
		owner, err := scalar(key+"context", "fragment.context.v1", subject, owned, owned...)
		if err != nil {
			return nil, err
		}
		text, err := scalar(key+"text", "fragment.text.v1", f.Text, f.TextOrigins, owned...)
		if err != nil {
			return nil, err
		}
		components = append(components, owner, text)
		if f.OccurrenceID != nil {
			id := *f.OccurrenceID
			if !operations.ValidID(id) || seen[id] {
				return nil, ErrInvalidSemantic
			}
			ref, err := scalar(key+"occurrence", "fragment.occurrence.v1", id, []string{subject, f.ID, id}, owned...)
			if err != nil {
				return nil, err
			}
			components = append(components, ref)
		}
	}
	return components, nil
}
