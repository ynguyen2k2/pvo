package history

import (
	"encoding/json"
	"testing"
)

func str(s string) *string { return &s }
func TestMeaningComponents(t *testing.T) {
	m := Meaning{ContextHistory: ContextHistory{OwnState: "active"}, ID: formID, ItemID: itemID, Definition: "意味", POS: str("noun"), Notes: str("Ghi chú"), DefinitionOrigins: []string{copiedID, itemID, formID}, NotesOrigins: []string{formID, itemID}}
	cs, e := MeaningComponents(m)
	if e != nil || len(cs) != 5 {
		t.Fatal(cs, e)
	}
	if cs[1].Key != "definition" || len(cs[1].Origins) != 3 || cs[2].Key != "notes" || len(cs[2].Origins) != 2 || cs[3].Key != "pos" {
		t.Fatal(cs)
	}
	var v textV1
	if e = json.Unmarshal(cs[1].Value, &v); e != nil || v.Text != m.Definition {
		t.Fatal(v, e)
	}
	if m.DefinitionOrigins[0] != copiedID {
		t.Fatal("input mutated")
	}
}
func TestSemanticInvalid(t *testing.T) {
	for _, mode := range []string{"bad-pos", "missing-origin", "duplicate-origin", "orphan-origin", "blank", "nul", "invalid-utf8", "same-id"} {
		t.Run(mode, func(t *testing.T) {
			m := Meaning{ContextHistory: ContextHistory{OwnState: "active"}, ID: formID, ItemID: itemID, Definition: "definition", DefinitionOrigins: []string{formID, itemID}}
			switch mode {
			case "bad-pos":
				m.POS = str("bad")
			case "missing-origin":
				m.DefinitionOrigins = []string{formID}
			case "duplicate-origin":
				m.DefinitionOrigins = append(m.DefinitionOrigins, itemID)
			case "orphan-origin":
				m.NotesOrigins = []string{formID}
			case "blank":
				m.Definition = " "
			case "nul":
				m.Definition = "a\x00"
			case "invalid-utf8":
				m.Definition = string([]byte{255})
			case "same-id":
				m.ItemID = formID
			}
			if _, e := MeaningComponents(m); e == nil {
				t.Fatal("invalid accepted")
			}
		})
	}
}
func TestUsageComponents(t *testing.T) {
	u := Usage{ContextHistory: ContextHistory{OwnState: "active"}, ID: formID, MeaningID: itemID, Description: "Use with friends", DescriptionOrigins: []string{itemID, formID}}
	cs, e := UsageComponents(u)
	if e != nil || len(cs) != 3 || cs[0].Kind != "usage.meaning.v1" || cs[1].Kind != "usage.description.v1" || cs[2].Kind != "usage.own_state.v1" {
		t.Fatal(cs, e)
	}
	u.Notes = str("note")
	if _, e = UsageComponents(u); e == nil {
		t.Fatal("missing note lineage accepted")
	}
}
