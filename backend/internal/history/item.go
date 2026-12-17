package history

import (
	"errors"
	"sort"

	"pvo.local/backend/internal/operations"
)

var ErrInvalidItem = errors.New("invalid item snapshot or incomplete lineage")

// Item is the scalar and type-membership portion of a knowledge item snapshot.
// Owned captures and media are intentionally not represented yet. Independent
// forms and meanings are not recursively copied into this snapshot.
// Catalog identifiers are not content identities and must not appear as origins.
type Item struct {
	ID, LanguageID, CanonicalFormID string
	OwnState                        string
	PriorState                      *string
	TypeIDs                         []string
	Notes                           *string
	NotesOrigins                    []string
}

// ItemComponents encodes independently retained fields. The caller must validate
// catalog membership, canonical ownership, live identity dispositions and full
// copied-content lineage inside the mutation transaction. This partial codec must
// not be used to mark a persisted aggregate revision complete.
func ItemComponents(i Item) ([]Component, error) {
	if !operations.ValidID(i.ID) || !operations.ValidID(i.LanguageID) || !operations.ValidID(i.CanonicalFormID) || i.ID == i.CanonicalFormID {
		return nil, ErrInvalidItem
	}
	switch i.OwnState {
	case "active", "archived":
		if i.PriorState != nil {
			return nil, ErrInvalidItem
		}
	case "soft_deleted":
		if i.PriorState == nil || (*i.PriorState != "active" && *i.PriorState != "archived") {
			return nil, ErrInvalidItem
		}
	default:
		return nil, ErrInvalidItem
	}
	cs := []Component{}
	add := func(key, value string, origins ...string) error {
		c, err := scalar(key, "item."+key+".v1", value, origins, i.ID)
		if err != nil {
			return err
		}
		cs = append(cs, c)
		return nil
	}
	if err := add("language", i.LanguageID, i.ID); err != nil {
		return nil, err
	}
	if err := add("canonical_form", i.CanonicalFormID, i.ID, i.CanonicalFormID); err != nil {
		return nil, err
	}
	if err := add("own_state", i.OwnState, i.ID); err != nil {
		return nil, err
	}
	if i.PriorState != nil {
		if err := add("prior_state", *i.PriorState, i.ID); err != nil {
			return nil, err
		}
	}
	types := append([]string(nil), i.TypeIDs...)
	sort.Strings(types)
	for n, id := range types {
		if !operations.ValidID(id) || (n > 0 && types[n-1] == id) {
			return nil, ErrInvalidItem
		}
		// Use opaque catalog IDs in the component key, never user text.
		c, err := scalar("type:"+id, "item.type.v1", id, []string{i.ID}, i.ID)
		if err != nil {
			return nil, err
		}
		cs = append(cs, c)
	}
	if i.Notes != nil {
		if err := add("notes", *i.Notes, i.NotesOrigins...); err != nil {
			return nil, ErrInvalidItem
		}
	} else if len(i.NotesOrigins) != 0 {
		return nil, ErrInvalidItem
	}
	return cs, nil
}
