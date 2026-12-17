package forms

import (
	"errors"
	"fmt"
	"slices"
	"unicode/utf8"

	"pvo.local/backend/internal/normalization"
	"pvo.local/backend/internal/operations"
)

var (
	ErrCanonicalCount = errors.New("replacement requires exactly one canonical form")
	ErrFormOwnership  = errors.New("replacement form is not owned by the item")
)

type FormInput struct {
	ID, Text  string
	Canonical bool
}

type CurrentForm struct {
	FormInput
	DirectLineage     bool
	HasLiveDependents bool
}

type ReplacementAction string

const (
	RetainForm ReplacementAction = "retain"
	CreateForm ReplacementAction = "create"
	UpdateForm ReplacementAction = "update"
	RetireForm ReplacementAction = "retire"
)

type FormChange struct {
	Action        ReplacementAction
	Before, After *FormInput
}

type ReplacementBlocker struct{ FormID, Reason string }

type IdentityCandidate struct{ ItemID, FormID, Text string }

type ReplacementPreview struct {
	Changes             []FormChange
	Blockers            []ReplacementBlocker
	Expected            []operations.Head
	Candidates          []IdentityCandidate
	CandidatesTruncated bool
}

// PreviewReplacement compares the entire proposed list with one current item snapshot.
// It returns changes and blockers, leaving confirmation and commit to later use cases.
func PreviewReplacement(current []CurrentForm, proposed []FormInput, required, expected []operations.Head) (ReplacementPreview, error) {
	if len(proposed) == 0 || len(proposed) > 1000 || len(expected) > 10000 {
		return ReplacementPreview{}, operations.ErrInvalid
	}
	if err := operations.MatchExpectedHeads(required, expected); err != nil {
		return ReplacementPreview{}, err
	}
	owned := make(map[string]CurrentForm, len(current))
	for _, form := range current {
		owned[form.ID] = form
	}
	preview := ReplacementPreview{Expected: slices.Clone(required)}
	seenIDs := make(map[string]bool, len(proposed))
	seenTexts := make(map[string]bool, len(proposed))
	canonical := 0
	for i, input := range proposed {
		if input.ID != "" {
			if !operations.ValidID(input.ID) || seenIDs[input.ID] {
				return ReplacementPreview{}, operations.ErrInvalid
			}
			if _, isOwned := owned[input.ID]; !isOwned {
				return ReplacementPreview{}, ErrFormOwnership
			}
			seenIDs[input.ID] = true
		}
		if utf8.RuneCountInString(input.Text) > 65536 {
			return ReplacementPreview{}, operations.ErrInvalid
		}
		text, err := normalization.Canonical(input.Text)
		if err != nil {
			return ReplacementPreview{}, fmt.Errorf("form %d: %w", i+1, err)
		}
		if seenTexts[text] {
			return ReplacementPreview{}, ErrDuplicateFormText
		}
		seenTexts[text] = true
		if input.Canonical {
			canonical++
		}
		input.Text = text
		if input.ID == "" {
			preview.Changes = append(preview.Changes, FormChange{Action: CreateForm, After: &input})
			continue
		}
		before := owned[input.ID]
		action := RetainForm
		if before.FormInput != input {
			action = UpdateForm
			if before.Text != input.Text && !before.DirectLineage {
				preview.Blockers = append(preview.Blockers, ReplacementBlocker{input.ID, "lineage_review_required"})
			}
		}
		preview.Changes = append(preview.Changes, FormChange{action, &before.FormInput, &input})
	}
	if canonical != 1 {
		return ReplacementPreview{}, ErrCanonicalCount
	}
	for _, existing := range current {
		if seenIDs[existing.ID] {
			continue
		}
		preview.Changes = append(preview.Changes, FormChange{Action: RetireForm, Before: &existing.FormInput})
		if !existing.DirectLineage {
			preview.Blockers = append(preview.Blockers, ReplacementBlocker{existing.ID, "lineage_review_required"})
		}
		if existing.HasLiveDependents {
			preview.Blockers = append(preview.Blockers, ReplacementBlocker{existing.ID, "dependent_content_requires_review"})
		}
	}
	return preview, nil
}
