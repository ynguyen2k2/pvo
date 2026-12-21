package history

import (
	"errors"
	"time"

	"pvo.local/backend/internal/operations"
)

var ErrInvalidRevision = errors.New("invalid revision plan")

// Revision is an append plan for a retained typed snapshot. The caller
// must validate the predecessor and live content within the mutation transaction.
type Revision struct {
	ID, SubjectID, PredecessorID, ChangeSetID string
	RecordedAt                                time.Time
	Components                                []Component
}

// FormRevision is the append plan produced by the form recorder.
type FormRevision = Revision

// PlanFormRevision returns nil for unchanged data (including origins). A nil
// before denotes first creation and must correspond to no existing head.
// IDs and time come from the trusted application, not the browser.
func PlanFormRevision(before *Form, after Form, predecessorID, revisionID, changeSetID string, at time.Time) (*FormRevision, error) {
	if !operations.ValidID(revisionID) || !operations.ValidID(changeSetID) || at.IsZero() {
		return nil, ErrInvalidRevision
	}
	if before == nil {
		if predecessorID != "" {
			return nil, ErrInvalidRevision
		}
	} else {
		if !operations.ValidID(predecessorID) || predecessorID == revisionID || before.ID != after.ID {
			return nil, ErrInvalidRevision
		}
		equal, e := EqualForm(*before, after)
		if e != nil {
			return nil, e
		}
		if equal {
			return nil, nil
		}
	}
	components, e := FormComponents(after)
	if e != nil {
		return nil, e
	}
	return &FormRevision{ID: revisionID, SubjectID: after.ID, PredecessorID: predecessorID, ChangeSetID: changeSetID, RecordedAt: at.UTC(), Components: components}, nil
}
