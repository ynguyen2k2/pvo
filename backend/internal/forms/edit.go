package forms

import (
	"errors"

	"pvo.local/backend/internal/history"
	"pvo.local/backend/internal/normalization"
)

var ErrDuplicateFormText = errors.New("alternate form duplicates an owned form")

// EditDirectForm prepares a text edit for a directly authored alternate form.
// Editing copied material requires an explicit lineage decision by a different use case.
func EditDirectForm(current history.Form, normalizedText string, siblingTexts []string) (history.Form, error) {
	if _, err := history.FormComponents(current); err != nil {
		return history.Form{}, err
	}
	if len(current.Origins) != 2 {
		return history.Form{}, history.ErrInvalidForm
	}
	for _, sibling := range siblingTexts {
		text, err := normalization.Canonical(sibling)
		if err != nil {
			return history.Form{}, err
		}
		if text == normalizedText {
			return history.Form{}, ErrDuplicateFormText
		}
	}
	current.Text = normalizedText
	return current, nil
}
