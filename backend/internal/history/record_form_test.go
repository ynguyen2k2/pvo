package history

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"pvo.local/backend/internal/operations"
)

type fakeFormHistory struct {
	live               Form
	head               *FormHead
	readErr, appendErr error
	appended           []FormRevision
	operation          string
}

func (s *fakeFormHistory) LoadLiveForm(context.Context, string) (Form, error) {
	return s.live, s.readErr
}
func (s *fakeFormHistory) LoadFormHead(context.Context, string) (*FormHead, error) {
	return s.head, nil
}
func (s *fakeFormHistory) AppendFormRevision(_ context.Context, op string, p FormRevision) error {
	if s.appendErr != nil {
		return s.appendErr
	}
	s.operation = op
	s.appended = append(s.appended, p)
	return nil
}
func persistedForm(t *testing.T) *FormHead {
	t.Helper()
	c, e := FormComponents(fixture())
	if e != nil {
		t.Fatal(e)
	}
	return &FormHead{ID: previousID, Retention: "complete", Components: c}
}
func record(t *testing.T, s *fakeFormHistory, expected string) (*FormRevision, error) {
	t.Helper()
	return RecordForm(context.Background(), s, formID, expected, revisionID, changeID, "test_form", time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC))
}
func TestRecordFormCreationAndEdit(t *testing.T) {
	s := &fakeFormHistory{live: fixture()}
	p, e := record(t, s, "")
	if e != nil || p == nil || len(s.appended) != 1 || s.operation != "test_form" || p.PredecessorID != "" {
		t.Fatal(p, e)
	}
	s.head = persistedForm(t)
	s.live.Text += "!"
	p, e = record(t, s, previousID)
	if e != nil || p == nil || p.PredecessorID != previousID || len(s.appended) != 2 {
		t.Fatal(p, e)
	}
}
func TestRecordFormNoChangeAndLineageChange(t *testing.T) {
	s := &fakeFormHistory{live: fixture(), head: persistedForm(t)}
	// JSONB can reorder keys and alter whitespace; that is not a revision.
	s.head.Components[0].Value = json.RawMessage(`{ "itemId":"` + itemID + `", "version":1 }`)
	s.live.Origins = []string{copiedID, itemID, formID}
	p, e := record(t, s, previousID)
	if e != nil || p != nil || len(s.appended) != 0 {
		t.Fatal(p, e)
	}
	s.live.Origins = []string{itemID, formID}
	p, e = record(t, s, previousID)
	if e != nil || p == nil || len(s.appended) != 1 {
		t.Fatal(p, e)
	}
}
func TestRecordFormRejectsInvalidHistory(t *testing.T) {
	for _, tc := range []struct {
		name     string
		alter    func(*fakeFormHistory)
		expected string
		want     error
	}{
		{"stale", func(s *fakeFormHistory) {}, revisionID, operations.ErrConflict},
		{"creation with existing head", func(s *fakeFormHistory) {}, "", operations.ErrConflict},
		{"missing head", func(s *fakeFormHistory) { s.head = nil }, previousID, operations.ErrConflict},
		{"partial", func(s *fakeFormHistory) { s.head.Retention = "partial" }, previousID, ErrIncompleteHistory},
		{"marker", func(s *fakeFormHistory) { s.head.Retention = "marker" }, previousID, ErrIncompleteHistory},
		{"missing component", func(s *fakeFormHistory) { s.head.Components = s.head.Components[:1] }, previousID, ErrIncompleteHistory},
		{"duplicate key", func(s *fakeFormHistory) { s.head.Components[1] = s.head.Components[0] }, previousID, ErrIncompleteHistory},
		{"unknown version", func(s *fakeFormHistory) { s.head.Components[1].Kind = "form.text.v2" }, previousID, ErrIncompleteHistory},
		{"unknown field", func(s *fakeFormHistory) {
			s.head.Components[0].Value = json.RawMessage(`{"version":1,"itemId":"` + itemID + `","extra":true}`)
		}, previousID, ErrIncompleteHistory},
		{"missing historical origin", func(s *fakeFormHistory) { s.head.Components[1].Origins = []string{itemID} }, previousID, ErrIncompleteHistory},
		{"wrong subject", func(s *fakeFormHistory) { s.live.ID = copiedID }, previousID, ErrIncompleteHistory},
		{"ownership changed", func(s *fakeFormHistory) { s.live.ItemID = copiedID }, previousID, ErrIncompleteHistory},
		{"missing live origin", func(s *fakeFormHistory) { s.live.Origins = []string{itemID} }, previousID, ErrInvalidForm},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := &fakeFormHistory{live: fixture(), head: persistedForm(t)}
			tc.alter(s)
			p, e := record(t, s, tc.expected)
			if p != nil || !errors.Is(e, tc.want) || len(s.appended) != 0 {
				t.Fatal(p, e, s.appended)
			}
		})
	}
}
func TestRecordFormPropagatesStoreFailures(t *testing.T) {
	fail := errors.New("storage failed")
	s := &fakeFormHistory{live: fixture(), readErr: fail}
	p, e := record(t, s, "")
	if p != nil || !errors.Is(e, fail) {
		t.Fatal(p, e)
	}
	s.readErr = nil
	s.appendErr = fail
	p, e = record(t, s, "")
	if p != nil || !errors.Is(e, fail) || len(s.appended) != 0 {
		t.Fatal(p, e)
	}
}
