// Package history defines versioned component codecs, independent of HTTP and SQL.
package history

import (
	"encoding/json"
	"errors"
	"pvo.local/backend/internal/operations"
	"sort"
	"strings"
	"unicode/utf8"
)

var ErrInvalidForm = errors.New("invalid form snapshot or incomplete lineage")

type Form struct {
	ID     string
	ItemID string
	Text   string
	// Origins are supplied by the trusted domain service from current lineage.
	// They include the form and owning item and all known copied-content origins.
	Origins []string
}
type Component struct {
	Key     string
	Kind    string
	Value   json.RawMessage
	Origins []string
}
type ownerV1 struct {
	Version int    `json:"version"`
	ItemID  string `json:"itemId"`
}
type textV1 struct {
	Version int    `json:"version"`
	Text    string `json:"text"`
}

// FormComponents produces a deterministic proposed snapshot. It does not infer
// provenance, normalize text, or persist a revision. Those require the domain service.
func FormComponents(f Form) ([]Component, error) {
	if !operations.ValidID(f.ID) || !operations.ValidID(f.ItemID) || f.ID == f.ItemID || !utf8.ValidString(f.Text) || strings.TrimSpace(f.Text) == "" || strings.ContainsRune(f.Text, 0) {
		return nil, ErrInvalidForm
	}
	origins := append([]string(nil), f.Origins...)
	sort.Strings(origins)
	seen := map[string]bool{}
	for _, id := range origins {
		if !operations.ValidID(id) || seen[id] {
			return nil, ErrInvalidForm
		}
		seen[id] = true
	}
	if !seen[f.ID] || !seen[f.ItemID] {
		return nil, ErrInvalidForm
	}
	owner, e := json.Marshal(ownerV1{1, f.ItemID})
	if e != nil {
		return nil, e
	}
	text, e := json.Marshal(textV1{1, f.Text})
	if e != nil {
		return nil, e
	}
	return []Component{{"owner", "form.owner.v1", owner, []string{f.ItemID}}, {"text", "form.text.v1", text, origins}}, nil
}

// EqualForm compares the full proposed snapshot, including content origins.
// A lineage-only change cannot silently be treated as an unchanged snapshot.
func EqualForm(a, b Form) (bool, error) {
	ac, e := FormComponents(a)
	if e != nil {
		return false, e
	}
	bc, e := FormComponents(b)
	if e != nil {
		return false, e
	}
	if a.ID != b.ID {
		return false, nil
	}
	for i, c := range ac {
		d := bc[i]
		if c.Key != d.Key || c.Kind != d.Kind || string(c.Value) != string(d.Value) || len(c.Origins) != len(d.Origins) {
			return false, nil
		}
		for j, o := range c.Origins {
			if o != d.Origins[j] {
				return false, nil
			}
		}
	}
	return true, nil
}
