package history

import (
	"testing"
	"time"
)

const revisionID = "00000000-0000-4000-8000-000000000004"
const changeID = "00000000-0000-4000-8000-000000000005"
const previousID = "00000000-0000-4000-8000-000000000006"

func TestPlanFormRevision(t *testing.T) {
	f := fixture()
	now := time.Now()
	p, e := PlanFormRevision(nil, f, "", revisionID, changeID, now)
	if e != nil || p == nil || p.SubjectID != f.ID || p.PredecessorID != "" || len(p.Components) != 2 {
		t.Fatal(p, e)
	}
	after := fixture()
	after.Origins = []string{copiedID, formID, itemID}
	p, e = PlanFormRevision(&f, after, previousID, revisionID, changeID, now)
	if e != nil || p != nil {
		t.Fatal("unchanged revision", p, e)
	}
	after.Origins = []string{formID, itemID}
	p, e = PlanFormRevision(&f, after, previousID, revisionID, changeID, now)
	if e != nil || p == nil || p.PredecessorID != previousID {
		t.Fatal("lineage change lost", p, e)
	}
}
func TestInvalidFormRevision(t *testing.T) {
	f := fixture()
	now := time.Now()
	for _, c := range []struct {
		before                        *Form
		predecessor, revision, change string
		at                            time.Time
	}{{nil, previousID, revisionID, changeID, now}, {&f, "", revisionID, changeID, now}, {&f, revisionID, revisionID, changeID, now}, {nil, "", "bad", changeID, now}, {nil, "", revisionID, "bad", now}, {nil, "", revisionID, changeID, time.Time{}}} {
		if p, e := PlanFormRevision(c.before, f, c.predecessor, c.revision, c.change, c.at); p != nil || e == nil {
			t.Fatal("invalid accepted", p, e)
		}
	}
}
