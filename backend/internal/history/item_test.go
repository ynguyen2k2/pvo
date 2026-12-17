package history

import (
	"encoding/json"
	"reflect"
	"testing"
)

const langID = "00000000-0000-4000-8000-000000000004"
const typeA = "00000000-0000-4000-8000-000000000005"
const typeB = "00000000-0000-4000-8000-000000000006"

func itemFixture() Item {
	return Item{ID: itemID, LanguageID: langID, CanonicalFormID: formID, OwnState: "active", TypeIDs: []string{typeB, typeA}, Notes: str("Ghi chú / 日本語"), NotesOrigins: []string{copiedID, itemID}}
}
func TestItemComponents(t *testing.T) {
	i := itemFixture()
	cs, err := ItemComponents(i)
	if err != nil || len(cs) != 6 {
		t.Fatal(cs, err)
	}
	if cs[0].Key != "language" || !reflect.DeepEqual(cs[0].Origins, []string{itemID}) || !reflect.DeepEqual(cs[1].Origins, []string{formID, itemID}) || cs[3].Key != "type:"+typeA || cs[4].Key != "type:"+typeB || cs[5].Key != "notes" {
		t.Fatal(cs)
	}
	var note textV1
	if err = json.Unmarshal(cs[5].Value, &note); err != nil || note.Text != *i.Notes || note.Version != 1 {
		t.Fatal(note, err)
	}
	if i.TypeIDs[0] != typeB || i.NotesOrigins[0] != copiedID {
		t.Fatal("input mutated")
	}
	i.TypeIDs = []string{typeA, typeB}
	i.NotesOrigins = []string{itemID, copiedID}
	other, err := ItemComponents(i)
	if err != nil || !reflect.DeepEqual(cs, other) {
		t.Fatal("unstable snapshot", err)
	}
}
func TestItemOptionalFields(t *testing.T) {
	i := itemFixture()
	i.TypeIDs = nil
	i.Notes = nil
	i.NotesOrigins = nil
	cs, e := ItemComponents(i)
	if e != nil || len(cs) != 3 {
		t.Fatal(cs, e)
	}
	i.Notes = str("")
	i.NotesOrigins = []string{itemID}
	cs, e = ItemComponents(i)
	if e != nil || len(cs) != 4 || cs[3].Key != "notes" {
		t.Fatal(cs, e)
	}
	i.OwnState = "soft_deleted"
	i.PriorState = str("archived")
	cs, e = ItemComponents(i)
	if e != nil || len(cs) != 5 || cs[3].Key != "prior_state" {
		t.Fatal(cs, e)
	}
}
func TestItemRejectsInvalid(t *testing.T) {
	cases := map[string]func(*Item){
		"bad item": func(i *Item) { i.ID = "bad" }, "bad language": func(i *Item) { i.LanguageID = "bad" }, "bad canonical": func(i *Item) { i.CanonicalFormID = "bad" }, "self canonical": func(i *Item) { i.CanonicalFormID = i.ID }, "bad state": func(i *Item) { i.OwnState = "merged" }, "missing prior": func(i *Item) { i.OwnState = "soft_deleted" }, "unexpected prior": func(i *Item) { i.PriorState = str("active") }, "invalid prior": func(i *Item) { i.OwnState = "soft_deleted"; i.PriorState = str("soft_deleted") }, "duplicate type": func(i *Item) { i.TypeIDs = []string{typeA, typeA} }, "bad type": func(i *Item) { i.TypeIDs = []string{"bad"} }, "missing note origin": func(i *Item) { i.NotesOrigins = []string{copiedID} }, "duplicate note origin": func(i *Item) { i.NotesOrigins = []string{itemID, itemID} }, "orphan origin": func(i *Item) { i.Notes = nil }, "nul note": func(i *Item) { i.Notes = str("a\x00") }, "invalid utf8": func(i *Item) { i.Notes = str(string([]byte{255})) },
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			i := itemFixture()
			change(&i)
			if _, e := ItemComponents(i); e == nil {
				t.Fatal("invalid item accepted")
			}
		})
	}
}
