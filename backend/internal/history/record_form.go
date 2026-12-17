package history

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"sort"
	"time"

	"pvo.local/backend/internal/operations"
)

var ErrIncompleteHistory = errors.New("form history is incomplete or inconsistent")

// FormHead is the persisted predecessor. Only complete, retained v1 form
// snapshots are supported by this ordinary-edit recorder. Redaction, restoration
// and merge need their own validated use cases.
type FormHead struct {
	ID, Retention string
	Components    []Component
}

// FormHistoryStore is bound to the same authorized, serialized mutation
// transaction as the live form edit. Append must not commit independently.
// LoadLiveForm reads the actual form and its trusted, already-written lineage.
type FormHistoryStore interface {
	LoadLiveForm(context.Context, string) (Form, error)
	LoadFormHead(context.Context, string) (*FormHead, error)
	AppendFormRevision(context.Context, string, FormRevision) error
}

// decodeFormHead fails closed for missing, unknown or redacted components.
// JSONB may reorder object keys, so compare decoded values, not raw JSON bytes.
func decodeFormHead(subject string, head *FormHead) (Form, error) {
	f := Form{ID: subject}
	if head == nil || head.Retention != "complete" || !operations.ValidID(head.ID) || len(head.Components) != 2 {
		return f, ErrIncompleteHistory
	}
	seen := map[string]bool{}
	for _, c := range head.Components {
		if seen[c.Key] {
			return f, ErrIncompleteHistory
		}
		seen[c.Key] = true
		switch c.Key {
		case "owner":
			var v ownerV1
			if c.Kind != "form.owner.v1" || json.Unmarshal(c.Value, &v) != nil || v.Version != 1 || !reflect.DeepEqual(c.Origins, []string{v.ItemID}) || !exactPayload(c.Value, v) {
				return f, ErrIncompleteHistory
			}
			f.ItemID = v.ItemID
		case "text":
			var v textV1
			if c.Kind != "form.text.v1" || json.Unmarshal(c.Value, &v) != nil || v.Version != 1 || !exactPayload(c.Value, v) {
				return f, ErrIncompleteHistory
			}
			f.Text = v.Text
			f.Origins = append([]string(nil), c.Origins...)
			sort.Strings(f.Origins)
		default:
			return f, ErrIncompleteHistory
		}
	}
	if _, err := FormComponents(f); err != nil {
		return f, ErrIncompleteHistory
	}
	return f, nil
}

func exactPayload(raw json.RawMessage, expected any) bool {
	b, err := json.Marshal(expected)
	if err != nil {
		return false
	}
	var actual, want any
	return json.Unmarshal(raw, &actual) == nil && json.Unmarshal(b, &want) == nil && reflect.DeepEqual(actual, want)
}

// RecordForm reads the actual new state and previous revision inside the existing
// transaction. The trusted caller must establish creation eligibility, required
// heads, live lineage closure, authorization and final invariants; no HTTP route
// is enabled by this function. An empty expectedHead is reserved for creation.
func RecordForm(ctx context.Context, store FormHistoryStore, subject, expectedHead, revision, changeSet, operation string, at time.Time) (*FormRevision, error) {
	if store == nil || !operations.ValidID(subject) || operation == "" || (expectedHead != "" && !operations.ValidID(expectedHead)) {
		return nil, ErrInvalidRevision
	}
	live, err := store.LoadLiveForm(ctx, subject)
	if err != nil {
		return nil, err
	}
	if live.ID != subject {
		return nil, ErrIncompleteHistory
	}
	head, err := store.LoadFormHead(ctx, subject)
	if err != nil {
		return nil, err
	}
	var before *Form
	if head == nil {
		if expectedHead != "" {
			return nil, operations.ErrConflict
		}
	} else {
		if head.ID != expectedHead {
			return nil, operations.ErrConflict
		}
		old, err := decodeFormHead(subject, head)
		if err != nil {
			return nil, err
		}
		// Ordinary form edits must not transfer ownership. Merge has a separate plan.
		if old.ItemID != live.ItemID {
			return nil, ErrIncompleteHistory
		}
		before = &old
	}
	plan, err := PlanFormRevision(before, live, expectedHead, revision, changeSet, at)
	if err != nil || plan == nil {
		return plan, err
	}
	if err = store.AppendFormRevision(ctx, operation, *plan); err != nil {
		return nil, err
	}
	return plan, nil
}
