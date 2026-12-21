package history

import (
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"
)

const (
	captureA     = "00000000-0000-4000-8000-000000000020"
	captureB     = "00000000-0000-4000-8000-000000000021"
	mediaA       = "00000000-0000-4000-8000-000000000022"
	mediaB       = "00000000-0000-4000-8000-000000000023"
	occurrenceID = "00000000-0000-4000-8000-000000000024"
	fragmentA    = "00000000-0000-4000-8000-000000000025"
	fragmentB    = "00000000-0000-4000-8000-000000000026"
	dimensionA   = "00000000-0000-4000-8000-000000000027"
	dimensionB   = "00000000-0000-4000-8000-000000000028"
)

func ownedItemFixture() Item {
	item := itemFixture()
	at := time.Date(2026, 12, 18, 19, 25, 30, 4000, time.FixedZone("fixture", 7*60*60))
	item.Captures = []Capture{
		{ID: captureB, ItemID: item.ID, OriginalText: "Synthetic Japanese 日本語", OriginalOrigins: []string{item.ID, captureB}},
		{
			ID: captureA, ItemID: item.ID, OriginalText: "  cafe\u0301\r\nViệt語  ",
			CapturedAt: &at, OriginalOrigins: []string{copiedID, captureA, item.ID},
			OccurrenceID: str(occurrenceID),
			Media: []CaptureMedia{
				{ID: mediaB, CaptureID: captureA, Kind: "image", Locator: "image-fixture", LocatorOrigins: []string{mediaB, captureA, item.ID}},
				{ID: mediaA, CaptureID: captureA, Kind: "audio", Locator: "audio-fixture",
					LocatorOrigins: []string{item.ID, captureA, mediaA, copiedID},
					Notes:          str(""), NotesOrigins: []string{item.ID, captureA, mediaA}},
			},
		},
	}
	return item
}

func assertOwnedComponent(t *testing.T, components []Component, key, kind, text string, origins ...string) {
	t.Helper()
	slices.Sort(origins)
	i := slices.IndexFunc(components, func(c Component) bool { return c.Key == key })
	if i < 0 {
		t.Fatalf("missing component %s", key)
	}
	c := components[i]
	var value textV1
	if err := json.Unmarshal(c.Value, &value); err != nil || value != (textV1{1, text}) ||
		c.Kind != kind || !slices.Equal(c.Origins, origins) {
		t.Fatalf("wrong typed data or lineage for %s: %+v, %v", key, c, err)
	}
}

func TestItemOwnedCaptureAndMediaComponents(t *testing.T) {
	item := ownedItemFixture()
	got, err := ItemComponents(item)
	if err != nil {
		t.Fatal(err)
	}
	assertOwnedComponent(t, got, "capture:"+captureA+":original_text", "capture.original_text.v1",
		item.Captures[1].OriginalText, itemID, captureA, copiedID)
	assertOwnedComponent(t, got, "capture:"+captureA+":occurrence", "capture.occurrence.v1",
		occurrenceID, itemID, captureA, occurrenceID)
	assertOwnedComponent(t, got, "capture:"+captureA+":captured_at", "capture.captured_at.v1",
		"2026-12-18T12:25:30.000004Z", itemID, captureA)
	assertOwnedComponent(t, got, "media:"+mediaA+":locator", "media.locator.v1",
		"audio-fixture", itemID, captureA, mediaA, copiedID)
	assertOwnedComponent(t, got, "media:"+mediaA+":notes", "media.notes.v1", "", itemID, captureA, mediaA)
	if len(got) != 19 || item.Captures[0].ID != captureB || item.Captures[1].Media[0].ID != mediaB {
		t.Fatal("unexpected owned component count or input order changed")
	}
	slices.Reverse(item.Captures[1].Media)
	slices.Reverse(item.Captures)
	reordered, err := ItemComponents(item)
	if err != nil || !reflect.DeepEqual(got, reordered) {
		t.Fatalf("owned snapshot changed after reordering: %v", err)
	}
}

func TestItemRejectsInvalidOwnedRecords(t *testing.T) {
	for name, alter := range map[string]func(*Item){
		"foreign capture":                   func(i *Item) { i.Captures[0].ItemID = copiedID },
		"blank original":                    func(i *Item) { i.Captures[1].OriginalText = "" },
		"missing original lineage":          func(i *Item) { i.Captures[1].OriginalOrigins = []string{itemID} },
		"reference aliases an owned record": func(i *Item) { i.Captures[1].OccurrenceID = str(mediaB) },
		"duplicate media identity":          func(i *Item) { i.Captures[1].Media[0].ID = mediaA },
		"foreign media":                     func(i *Item) { i.Captures[1].Media[0].CaptureID = captureB },
		"invalid media kind":                func(i *Item) { i.Captures[1].Media[0].Kind = "unknown" },
		"missing locator lineage":           func(i *Item) { i.Captures[1].Media[0].LocatorOrigins = nil },
		"orphan notes lineage":              func(i *Item) { i.Captures[1].Media[1].Notes = nil },
	} {
		t.Run(name, func(t *testing.T) {
			item := ownedItemFixture()
			alter(&item)
			got, err := ItemComponents(item)
			if !errors.Is(err, ErrInvalidItem) || got != nil {
				t.Fatalf("invalid owned records yielded %d components, error %v", len(got), err)
			}
		})
	}
}

func contextFixture() ContextHistory {
	return ContextHistory{
		OwnState: "soft_deleted", PriorState: str("archived"),
		Assignments: []Assignment{
			{DimensionID: dimensionB, State: "unspecified"},
			{DimensionID: dimensionA, State: "explicit", ValueIDs: []string{typeB, typeA}},
		},
		Fragments: []Fragment{
			{ID: fragmentB, ContextID: formID, Text: "Synthetic fragment B", TextOrigins: []string{formID, fragmentB}},
			{ID: fragmentA, ContextID: formID, Text: "Synthetic fragment A", OccurrenceID: str(occurrenceID), TextOrigins: []string{copiedID, formID, fragmentA}},
		},
	}
}

func TestContextOwnedHistory(t *testing.T) {
	history := contextFixture()
	meaning := Meaning{ContextHistory: history, ID: formID, ItemID: itemID,
		Definition: "Synthetic definition", DefinitionOrigins: []string{formID, itemID}}
	components, err := MeaningComponents(meaning)
	if err != nil {
		t.Fatal(err)
	}
	assertOwnedComponent(t, components, "own_state", "meaning.own_state.v1", "soft_deleted", formID)
	assertOwnedComponent(t, components, "prior_state", "meaning.prior_state.v1", "archived", formID)
	assertOwnedComponent(t, components, "assignment:"+dimensionA+":value:"+typeA, "assignment.value.v1", typeA, formID, typeA)
	assertOwnedComponent(t, components, "assignment:"+dimensionB+":state", "assignment.state.v1", "unspecified", formID)
	assertOwnedComponent(t, components, "fragment:"+fragmentA+":text", "fragment.text.v1", history.Fragments[1].Text,
		formID, fragmentA, copiedID)
	assertOwnedComponent(t, components, "fragment:"+fragmentA+":occurrence", "fragment.occurrence.v1", occurrenceID,
		formID, fragmentA, occurrenceID)
	slices.Reverse(history.Assignments[1].ValueIDs)
	slices.Reverse(history.Assignments)
	slices.Reverse(history.Fragments)
	reordered, err := MeaningComponents(meaning)
	if err != nil || !reflect.DeepEqual(reordered, components) {
		t.Fatalf("owned context snapshot changed after reordering: %v", err)
	}

	usage := Usage{
		ContextHistory: ContextHistory{OwnState: "active", Assignments: []Assignment{{DimensionID: dimensionA, State: "inherited"}}},
		ID:             formID, MeaningID: itemID, Description: "Synthetic usage", DescriptionOrigins: []string{formID, itemID},
	}
	got, err := UsageComponents(usage)
	if err != nil || len(got) != 4 {
		t.Fatalf("usage inheritance must retain state without effective values: %v", err)
	}
	assertOwnedComponent(t, got, "assignment:"+dimensionA+":state", "assignment.state.v1", "inherited", formID)
}

func TestContextRejectsInvalidOwnedHistory(t *testing.T) {
	for name, alter := range map[string]func(*ContextHistory){
		"deleted without prior state":  func(h *ContextHistory) { h.PriorState = nil },
		"meaning cannot inherit":       func(h *ContextHistory) { h.Assignments[0].State = "inherited" },
		"duplicate dimension":          func(h *ContextHistory) { h.Assignments[0].DimensionID = dimensionA },
		"explicit without values":      func(h *ContextHistory) { h.Assignments[1].ValueIDs = nil },
		"unspecified with values":      func(h *ContextHistory) { h.Assignments[1].State = "unspecified" },
		"duplicate value":              func(h *ContextHistory) { h.Assignments[1].ValueIDs = []string{typeA, typeA} },
		"foreign fragment":             func(h *ContextHistory) { h.Fragments[0].ContextID = copiedID },
		"duplicate fragment":           func(h *ContextHistory) { h.Fragments[0].ID = fragmentA },
		"fragment without own lineage": func(h *ContextHistory) { h.Fragments[0].TextOrigins = []string{formID} },
	} {
		t.Run(name, func(t *testing.T) {
			history := contextFixture()
			alter(&history)
			got, err := MeaningComponents(Meaning{ContextHistory: history, ID: formID, ItemID: itemID,
				Definition: "Synthetic", DefinitionOrigins: []string{formID, itemID}})
			if !errors.Is(err, ErrInvalidSemantic) || got != nil {
				t.Fatalf("invalid owned history yielded %d components, error %v", len(got), err)
			}
		})
	}
}
