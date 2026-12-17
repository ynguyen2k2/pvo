package operations

import (
	"context"
	"errors"
	"testing"
	"time"
)

const owner = "00000000-0000-4000-8000-000000000001"
const rev = "00000000-0000-4000-8000-000000000002"
const op = "00000000-0000-4000-8000-000000000003"

type fakeTx struct {
	now, epoch time.Time
	receipt    *Receipt
	denied     bool
	stale      bool
	saves      int
	authCalls  int
	denyFinal  bool
}

func (f *fakeTx) Authorize(context.Context, string, [32]byte) (time.Time, time.Time, error) {
	f.authCalls++
	if f.denied || (f.denyFinal && f.authCalls == 2) {
		return time.Time{}, time.Time{}, ErrUnavailable
	}
	return f.epoch, f.now, nil
}
func (f *fakeTx) Lookup(context.Context, string, string) (*Receipt, error) { return f.receipt, nil }
func (f *fakeTx) CheckHeads(context.Context, []Head) error {
	if f.stale {
		return ErrConflict
	}
	return nil
}
func (f *fakeTx) Save(_ context.Context, _ Request, r Receipt) error {
	f.receipt = &r
	f.saves++
	return nil
}

type fakeRunner struct {
	tx         *fakeTx
	failCommit bool
}

func (f fakeRunner) Run(_ context.Context, fn func(Tx) error) error {
	copy := *f.tx
	e := fn(&copy)
	if e != nil {
		return e
	}
	*f.tx = copy
	if f.failCommit {
		return errors.New("lost commit response")
	}
	return nil
}
func fixture() (*fakeTx, Service, Request, Work, *int) {
	n := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	f := &fakeTx{now: n, epoch: n.Add(-time.Hour)}
	s := Service{Runner: fakeRunner{tx: f}, Key: make([]byte, 32)}
	r := Request{OwnerID: owner, Key: key(n), Method: "POST", Path: "/items", Kind: "capture", Canonical: []byte(`{"text":"sample"}`), Expected: []Head{{owner, rev}}}
	count := new(int)
	w := Work{RequiredHeads: func(context.Context, Tx) ([]Head, error) { return []Head{{owner, rev}}, nil }, Apply: func(context.Context, Tx, time.Time) (Outcome, error) {
		*count++
		return Outcome{OperationID: op, ChangeSetID: op, AffectedHeads: []Head{{owner, rev}}, CreatedIDs: []string{owner}, UpdatedIDs: []string{}, RetiredIDs: []string{}, RemovedIDs: []string{}}, nil
	}, ValidateFinal: func(context.Context, Tx) error { return nil }}
	return f, s, r, w, count
}
func TestMutationReplay(t *testing.T) {
	f, s, r, w, c := fixture()
	a, e := s.Execute(context.Background(), r, w)
	if e != nil {
		t.Fatal(e)
	}
	f.now = f.now.Add(time.Hour)
	f.stale = true
	b, e := s.Execute(context.Background(), r, w)
	if e != nil || a.OperationID != b.OperationID || *c != 1 || f.saves != 1 {
		t.Fatal(b, e, *c, f.saves)
	}
}
func TestMutationMismatch(t *testing.T) {
	_, s, r, w, c := fixture()
	_, e := s.Execute(context.Background(), r, w)
	if e != nil {
		t.Fatal(e)
	}
	r.Canonical = []byte(`{"text":"other"}`)
	_, e = s.Execute(context.Background(), r, w)
	if !errors.Is(e, ErrMismatch) || *c != 1 {
		t.Fatal(e)
	}
}
func TestMutationGuards(t *testing.T) {
	for _, mode := range []string{"missing", "duplicate", "stale", "denied", "expired", "restore"} {
		t.Run(mode, func(t *testing.T) {
			f, s, r, w, c := fixture()
			switch mode {
			case "missing":
				r.Expected = nil
			case "duplicate":
				r.Expected = append(r.Expected, r.Expected...)
			case "stale":
				f.stale = true
			case "denied":
				f.denied = true
			case "expired":
				f.now = f.now.Add(time.Hour)
			case "restore":
				f.epoch = f.now.Add(time.Second)
			}
			_, e := s.Execute(context.Background(), r, w)
			if e == nil || *c != 0 || f.saves != 0 {
				t.Fatal(e, *c)
			}
		})
	}
}
func TestMutationRollback(t *testing.T) {
	for _, mode := range []string{"invariant", "session", "outcome"} {
		t.Run(mode, func(t *testing.T) {
			f, s, r, w, _ := fixture()
			switch mode {
			case "invariant":
				w.ValidateFinal = func(context.Context, Tx) error { return ErrInvalid }
			case "session":
				f.denyFinal = true
			case "outcome":
				w.Apply = func(context.Context, Tx, time.Time) (Outcome, error) { return Outcome{}, nil }
			}
			o, e := s.Execute(context.Background(), r, w)
			if e == nil || o.OperationID != "" || f.receipt != nil {
				t.Fatal(o, e)
			}
		})
	}
}
func TestMutationLostCommit(t *testing.T) {
	f, s, r, w, c := fixture()
	s.Runner = fakeRunner{tx: f, failCommit: true}
	o, e := s.Execute(context.Background(), r, w)
	if e == nil || o.OperationID != "" || f.receipt == nil {
		t.Fatal(o, e)
	}
	s.Runner = fakeRunner{tx: f}
	o, e = s.Execute(context.Background(), r, w)
	if e != nil || o.OperationID != op || *c != 1 {
		t.Fatal(o, e, *c)
	}
}
func TestMutationBlockedReceipt(t *testing.T) {
	for _, mode := range []string{"blocked", "expired", "restore", "denied"} {
		t.Run(mode, func(t *testing.T) {
			f, s, r, w, c := fixture()
			_, e := s.Execute(context.Background(), r, w)
			if e != nil {
				t.Fatal(e)
			}
			switch mode {
			case "blocked":
				f.receipt.Blocked = true
			case "expired":
				f.now = f.now.Add(8 * 24 * time.Hour)
			case "restore":
				f.epoch = f.now.Add(time.Second)
			case "denied":
				f.denied = true
			}
			_, e = s.Execute(context.Background(), r, w)
			if e == nil || *c != 1 {
				t.Fatal(e)
			}
		})
	}
}
