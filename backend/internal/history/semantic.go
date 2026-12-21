package history

import (
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"unicode/utf8"

	"pvo.local/backend/internal/operations"
)

var ErrInvalidSemantic = errors.New("invalid semantic snapshot or incomplete lineage")

// Meaning and Usage retain their own fields, assignments and owned fragments.
// Each content field requires its own trusted provenance; never copy origins
// from an unrelated field. Nil optional fields have no retained component.
type Meaning struct {
	ContextHistory
	ID, ItemID, Definition          string
	POS, Notes                      *string
	DefinitionOrigins, NotesOrigins []string
}
type Usage struct {
	ContextHistory
	ID, MeaningID, Description       string
	Notes                            *string
	DescriptionOrigins, NotesOrigins []string
}

func scalar(key, kind, value string, origins []string, required ...string) (Component, error) {
	if !utf8.ValidString(value) || strings.ContainsRune(value, 0) {
		return Component{}, ErrInvalidSemantic
	}
	ids, valid := componentOrigins(origins, required...)
	if !valid {
		return Component{}, ErrInvalidSemantic
	}
	raw, err := json.Marshal(textV1{1, value})
	return Component{Key: key, Kind: kind, Value: raw, Origins: ids}, err
}

func componentOrigins(origins []string, required ...string) ([]string, bool) {
	ids := append([]string(nil), origins...)
	sort.Strings(ids)
	seen := map[string]bool{}
	for _, id := range ids {
		if !operations.ValidID(id) || seen[id] {
			return nil, false
		}
		seen[id] = true
	}
	for _, id := range required {
		if !seen[id] {
			return nil, false
		}
	}
	return ids, true
}

func semantic(id, owner, ownerKey, kind, key, content string, origins []string, notes *string, noteOrigins []string) ([]Component, error) {
	if !operations.ValidID(id) || !operations.ValidID(owner) || id == owner || strings.TrimSpace(content) == "" {
		return nil, ErrInvalidSemantic
	}
	ref, e := scalar(ownerKey, kind+"."+ownerKey+".v1", owner, []string{owner}, owner)
	if e != nil {
		return nil, e
	}
	text, e := scalar(key, kind+"."+key+".v1", content, origins, id, owner)
	if e != nil {
		return nil, e
	}
	cs := []Component{ref, text}
	if notes != nil {
		n, e := scalar("notes", kind+".notes.v1", *notes, noteOrigins, id, owner)
		if e != nil {
			return nil, e
		}
		cs = append(cs, n)
	} else if len(noteOrigins) != 0 {
		return nil, ErrInvalidSemantic
	}
	return cs, nil
}
func MeaningComponents(m Meaning) ([]Component, error) {
	cs, e := semantic(m.ID, m.ItemID, "item", "meaning", "definition", m.Definition, m.DefinitionOrigins, m.Notes, m.NotesOrigins)
	if e != nil {
		return nil, e
	}
	if m.POS != nil {
		switch *m.POS {
		case "noun", "verb", "adjective", "adverb", "pronoun", "determiner", "article", "preposition", "conjunction", "interjection", "numeral", "particle", "auxiliary", "modal", "other":
		default:
			return nil, ErrInvalidSemantic
		}
		c, e := scalar("pos", "meaning.pos.v1", *m.POS, []string{m.ID}, m.ID)
		if e != nil {
			return nil, e
		}
		cs = append(cs, c)
	}
	return appendContextHistory(cs, "meaning", m.ID, m.ContextHistory, false)
}
func UsageComponents(u Usage) ([]Component, error) {
	cs, err := semantic(u.ID, u.MeaningID, "meaning", "usage", "description", u.Description, u.DescriptionOrigins, u.Notes, u.NotesOrigins)
	if err != nil {
		return nil, err
	}
	return appendContextHistory(cs, "usage", u.ID, u.ContextHistory, true)
}
