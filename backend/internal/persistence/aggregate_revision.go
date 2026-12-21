package persistence

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"pvo.local/backend/internal/history"
	"pvo.local/backend/internal/operations"
)

// aggregateRevisionTarget describes a versioned subject affected by a trusted
// mutation. An empty predecessor is reserved for a new identity.
type aggregateRevisionTarget struct {
	Kind, SubjectID, PredecessorID, RevisionID string
}

// recordAggregateRevisions verifies stored predecessors before applying a
// validated write, and verifies all heads after appending. The caller must
// authorize and serialize the mutation, supply the full affected set, write
// complete lineage, and propagate errors to the enclosing transaction. Domain
// validation and the receipt are the responsibility of the calling use case.
func (m MutationTx) recordAggregateRevisions(
	ctx context.Context, targets []aggregateRevisionTarget, changeSet, operation string,
	at time.Time, apply func() error,
) ([]operations.Head, error) {
	if len(targets) == 0 || apply == nil || !operations.ValidID(changeSet) || operation == "" || at.IsZero() {
		return nil, history.ErrInvalidRevision
	}
	targets = slices.Clone(targets)
	subjects, revisions := make(map[string]bool, len(targets)), make(map[string]bool, len(targets))
	before := make([][]history.Component, len(targets))
	for i, target := range targets {
		if !operations.ValidID(target.SubjectID) || !operations.ValidID(target.RevisionID) ||
			(target.PredecessorID != "" && !operations.ValidID(target.PredecessorID)) ||
			target.PredecessorID == target.RevisionID || subjects[target.SubjectID] || revisions[target.RevisionID] {
			return nil, history.ErrInvalidRevision
		}
		subjects[target.SubjectID], revisions[target.RevisionID] = true, true
		var err error
		before[i], err = m.validateAggregatePredecessor(ctx, target)
		if err != nil {
			return nil, err
		}
	}
	if err := apply(); err != nil {
		return nil, err
	}

	expected := make([]history.Revision, len(targets))
	for i, target := range targets {
		components, err := m.loadAggregateComponents(ctx, target)
		if err != nil {
			return nil, err
		}
		if before[i] != nil && !sameAggregateOwner(target.Kind, before[i], components) {
			return nil, history.ErrIncompleteHistory
		}
		id := target.RevisionID
		if history.EqualComponents(before[i], components) {
			id = target.PredecessorID
		}
		expected[i] = history.Revision{ID: id, SubjectID: target.SubjectID, PredecessorID: target.PredecessorID,
			ChangeSetID: changeSet, RecordedAt: at.UTC(), Components: components}
	}
	affected := make([]operations.Head, 0, len(targets))
	for _, p := range expected {
		if p.ID != p.PredecessorID {
			if err := appendRevision(ctx, m.tx, operation, p); err != nil {
				return nil, err
			}
			affected = append(affected, operations.Head{SubjectID: p.SubjectID, RevisionID: p.ID})
		}
	}

	// Recheck after the last append, including targets for which nothing changed.
	for i, p := range expected {
		head, err := loadRevisionHead(ctx, m.tx, p.SubjectID)
		if err != nil {
			return nil, err
		}
		live, err := m.loadAggregateComponents(ctx, targets[i])
		if err != nil {
			return nil, err
		}
		if !matchesAggregateHead(head, p.ID, live) || !history.EqualComponents(p.Components, live) {
			return nil, history.ErrIncompleteHistory
		}
	}
	return affected, nil
}

func (m MutationTx) validateAggregatePredecessor(ctx context.Context, target aggregateRevisionTarget) ([]history.Component, error) {
	read := m.aggregateReader(target.Kind)
	if read == nil {
		return nil, history.ErrInvalidRevision
	}
	head, err := loadRevisionHead(ctx, m.tx, target.SubjectID)
	if err != nil {
		return nil, err
	}
	if target.PredecessorID == "" {
		if head != nil {
			return nil, operations.ErrConflict
		}
		var exists bool
		err = m.tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM pvo.identity WHERE id = $1)", target.SubjectID).Scan(&exists)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, operations.ErrConflict
		}
		return nil, nil
	}
	if head == nil || head.ID != target.PredecessorID {
		return nil, operations.ErrConflict
	}
	components, err := read(ctx, target.SubjectID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, history.ErrIncompleteHistory
	}
	if err != nil {
		return nil, err
	}
	if !matchesAggregateHead(head, target.PredecessorID, components) {
		return nil, history.ErrIncompleteHistory
	}
	return components, nil
}

func (m MutationTx) loadAggregateComponents(ctx context.Context, target aggregateRevisionTarget) ([]history.Component, error) {
	read := m.aggregateReader(target.Kind)
	if read == nil {
		return nil, history.ErrInvalidRevision
	}
	return read(ctx, target.SubjectID)
}

func (m MutationTx) aggregateReader(kind string) func(context.Context, string) ([]history.Component, error) {
	switch kind {
	case "item":
		return m.ItemHistoryComponents
	case "meaning":
		return m.MeaningHistoryComponents
	case "usage":
		return m.UsageHistoryComponents
	case "form":
		return m.formHistoryComponents
	case "value":
		return m.classificationValueHistoryComponents
	case "relationship":
		return m.relationshipHistoryComponents
	case "source":
		return m.sourceHistoryComponents
	case "occurrence":
		return m.occurrenceHistoryComponents
	default:
		return nil
	}
}

func (m MutationTx) formHistoryComponents(ctx context.Context, id string) ([]history.Component, error) {
	form, err := (formHistoryStore{m.tx}).LoadLiveForm(ctx, id)
	if err != nil {
		return nil, err
	}
	return history.FormComponents(form)
}

func matchesAggregateHead(head *history.RevisionHead, revision string, live []history.Component) bool {
	return head != nil && head.ID == revision && head.Retention == "complete" && history.EqualComponents(live, head.Components)
}

func sameAggregateOwner(kind string, before, after []history.Component) bool {
	var ownerKey string
	switch kind {
	case "meaning":
		ownerKey = "item"
	case "usage":
		ownerKey = "meaning"
	case "form":
		ownerKey = "owner"
	case "value":
		ownerKey = "dimension_id"
	case "occurrence":
		ownerKey = "source"
	default:
		return true
	}
	find := func(components []history.Component) int {
		return slices.IndexFunc(components, func(c history.Component) bool { return c.Key == ownerKey })
	}
	a, b := find(before), find(after)
	return a >= 0 && b >= 0 && history.EqualComponents(before[a:a+1], after[b:b+1])
}
