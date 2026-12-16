package history

import (
	"encoding/json"
	"testing"
)

const formID = "00000000-0000-4000-8000-000000000001"
const itemID = "00000000-0000-4000-8000-000000000002"
const copiedID = "00000000-0000-4000-8000-000000000003"

func fixture() Form {
	return Form{formID, itemID, "今日はいい天気ですね。\nXin chào.", []string{itemID, formID, copiedID}}
}
func TestFormComponents(t *testing.T) {
	f := fixture()
	c, e := FormComponents(f)
	if e != nil || len(c) != 2 {
		t.Fatal(c, e)
	}
	var v textV1
	if e = json.Unmarshal(c[1].Value, &v); e != nil || v.Text != f.Text || v.Version != 1 {
		t.Fatal(v, e)
	}
	if c[0].Key != "owner" || c[1].Key != "text" || len(c[1].Origins) != 3 || c[1].Origins[0] != formID || c[1].Origins[2] != copiedID {
		t.Fatal(c)
	}
	if f.Origins[0] != itemID {
		t.Fatal("mutated caller")
	}
}
func TestInvalidForm(t *testing.T) {
	for _, mode := range []string{"blank", "nul", "utf8", "missing", "duplicate", "badid", "same"} {
		t.Run(mode, func(t *testing.T) {
			f := fixture()
			switch mode {
			case "blank":
				f.Text = " \n"
			case "nul":
				f.Text = "a\x00b"
			case "utf8":
				f.Text = string([]byte{255})
			case "missing":
				f.Origins = []string{formID}
			case "duplicate":
				f.Origins = append(f.Origins, formID)
			case "badid":
				f.ID = "bad"
			case "same":
				f.ID = itemID
			}
			if _, e := FormComponents(f); e == nil {
				t.Fatal("invalid form accepted")
			}
		})
	}
}
func TestFormEquality(t *testing.T) {
	a, b := fixture(), fixture()
	b.Origins = []string{copiedID, formID, itemID}
	if ok, e := EqualForm(a, b); !ok || e != nil {
		t.Fatal(ok, e)
	}
	b.Origins = []string{formID, itemID}
	if ok, e := EqualForm(a, b); ok || e != nil {
		t.Fatal(ok, e)
	}
	b = fixture()
	b.Text += "!"
	if ok, e := EqualForm(a, b); ok || e != nil {
		t.Fatal(ok, e)
	}
}
