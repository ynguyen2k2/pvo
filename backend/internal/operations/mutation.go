package operations

import (
	"context"
	"crypto/hmac"
	"errors"
	"regexp"
	"time"
)

var (
	ErrConflict    = errors.New("expected revision conflict")
	ErrMismatch    = errors.New("idempotency key reused for different request")
	ErrUnavailable = errors.New("receipt blocked, expired or from previous restore epoch")
	ErrInvalid     = errors.New("invalid mutation contract")
)
var uuidPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

func ValidID(id string) bool { return uuidPattern.MatchString(id) }

type Head struct {
	SubjectID  string `json:"subjectId"`
	RevisionID string `json:"revisionId"`
}

// Outcome contains identifiers and flags only; never retain user text or arbitrary JSON.
type Outcome struct {
	OperationID     string    `json:"operationId"`
	ChangeSetID     string    `json:"changeSetId,omitempty"`
	CommittedAt     time.Time `json:"committedAt"`
	AffectedHeads   []Head    `json:"affectedHeads"`
	CreatedIDs      []string  `json:"createdIds"`
	UpdatedIDs      []string  `json:"updatedIds"`
	RetiredIDs      []string  `json:"retiredIds"`
	RemovedIDs      []string  `json:"removedIds"`
	NoChange        bool      `json:"noChange"`
	ResultTruncated bool      `json:"resultTruncated"`
}
type Receipt struct {
	Epoch, Expires time.Time
	Verifier       [32]byte
	Blocked        bool
	Outcome        Outcome
}
type Request struct {
	OwnerID, Key, Method, Path, Kind string
	SessionHash                      [32]byte
	Canonical                        []byte // validated canonical bytes including kind, expected heads and every semantic input; never persisted
	Expected                         []Head
}

// Tx is scoped to a single locked database transaction. Implementations must not
// retain it beyond the callback. The trusted use case computes the complete guard set.
type Tx interface {
	Authorize(context.Context, string, [32]byte) (time.Time, time.Time, error) // epoch, database now
	Lookup(context.Context, string, string) (*Receipt, error)
	CheckHeads(context.Context, []Head) error
	Save(context.Context, Request, Receipt) error
}
type Runner interface {
	Run(context.Context, func(Tx) error) error
}
type Work struct {
	RequiredHeads func(context.Context, Tx) ([]Head, error)
	Apply         func(context.Context, Tx, time.Time) (Outcome, error)
	ValidateFinal func(context.Context, Tx) error
}
type Service struct {
	Runner Runner
	Key    []byte
}

func headsMap(h []Head) (map[string]string, error) {
	m := make(map[string]string, len(h))
	for _, v := range h {
		if !ValidID(v.SubjectID) || !ValidID(v.RevisionID) {
			return nil, ErrInvalid
		}
		if _, ok := m[v.SubjectID]; ok {
			return nil, ErrInvalid
		}
		m[v.SubjectID] = v.RevisionID
	}
	return m, nil
}

// MatchExpectedHeads verifies the entire required guard set, independent of order.
func MatchExpectedHeads(required, expected []Head) error {
	a, e := headsMap(required)
	if e != nil {
		return e
	}
	b, e := headsMap(expected)
	if e != nil {
		return e
	}
	if len(a) != len(b) {
		return ErrConflict
	}
	for k, v := range a {
		if b[k] != v {
			return ErrConflict
		}
	}
	return nil
}
func (o Outcome) Validate() error {
	if !ValidID(o.OperationID) || o.CommittedAt.IsZero() || o.ResultTruncated {
		return ErrInvalid
	} // bounded ordinary commands only; bulk contract remains gated
	if o.AffectedHeads == nil || len(o.AffectedHeads) > 1000 {
		return ErrInvalid
	}
	if _, e := headsMap(o.AffectedHeads); e != nil {
		return e
	}
	n := len(o.AffectedHeads)
	for _, list := range [][]string{o.CreatedIDs, o.UpdatedIDs, o.RetiredIDs, o.RemovedIDs} {
		if list == nil || len(list) > 1000 {
			return ErrInvalid
		}
		seen := map[string]bool{}
		for _, v := range list {
			if !ValidID(v) || seen[v] {
				return ErrInvalid
			}
			seen[v] = true
		}
		n += len(list)
	}
	if o.NoChange {
		if n != 0 || o.ChangeSetID != "" {
			return ErrInvalid
		}
	} else if !ValidID(o.ChangeSetID) || len(o.AffectedHeads) == 0 {
		return ErrInvalid
	}
	return nil
}

// Execute returns a success only after Runner confirms commit. RequiredHeads and
// ValidateFinal are mandatory trusted domain policies, not client callbacks.
// No domain route may call this until its complete validation/serialization exists.
func (s Service) Execute(ctx context.Context, r Request, w Work) (Outcome, error) {
	var out Outcome
	if s.Runner == nil || len(s.Key) != 32 || !ValidID(r.OwnerID) || r.Kind == "" || r.Method == "" || r.Path == "" || len(r.Canonical) == 0 || w.RequiredHeads == nil || w.Apply == nil || w.ValidateFinal == nil {
		return out, ErrInvalid
	}
	if _, e := KeyTime(r.Key); e != nil {
		return out, e
	}
	err := s.Runner.Run(ctx, func(tx Tx) error {
		epoch, now, e := tx.Authorize(ctx, r.OwnerID, r.SessionHash)
		if e != nil {
			return e
		}
		if epoch.IsZero() || now.IsZero() {
			return ErrInvalid
		}
		v, e := Verifier(s.Key, r.OwnerID, epoch.UTC().Format(time.RFC3339Nano), r.Method, r.Path, r.Canonical)
		if e != nil {
			return e
		}
		old, e := tx.Lookup(ctx, r.OwnerID, r.Key)
		if e != nil {
			return e
		}
		if old != nil {
			if old.Blocked || !old.Epoch.Equal(epoch) || !now.Before(old.Expires) {
				return ErrUnavailable
			}
			if !hmac.Equal(v[:], old.Verifier[:]) {
				return ErrMismatch
			}
			if e = old.Outcome.Validate(); e != nil {
				return e
			}
			out = old.Outcome
			return nil
		}
		if e = AdmitNew(r.Key, now, epoch); e != nil {
			return e
		}
		required, e := w.RequiredHeads(ctx, tx)
		if e != nil {
			return e
		}
		if e = MatchExpectedHeads(required, r.Expected); e != nil {
			return e
		}
		if e = tx.CheckHeads(ctx, required); e != nil {
			return e
		}
		result, e := w.Apply(ctx, tx, now)
		if e != nil {
			return e
		}
		result.CommittedAt = now
		if e = result.Validate(); e != nil {
			return e
		}
		if e = w.ValidateFinal(ctx, tx); e != nil {
			return e
		}
		// Recheck expiry/credential state after potentially lengthy work, before commit.
		latest, _, e := tx.Authorize(ctx, r.OwnerID, r.SessionHash)
		if e != nil {
			return e
		}
		if !latest.Equal(epoch) {
			return ErrUnavailable
		}
		if e = tx.Save(ctx, r, Receipt{Epoch: epoch, Expires: now.Add(7 * 24 * time.Hour), Verifier: v, Outcome: result}); e != nil {
			return e
		}
		out = result
		return nil
	})
	if err != nil {
		return Outcome{}, err
	}
	return out, nil
}
