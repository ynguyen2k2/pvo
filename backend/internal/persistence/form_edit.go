package persistence

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"pvo.local/backend/internal/forms"
	"pvo.local/backend/internal/history"
	"pvo.local/backend/internal/normalization"
	"pvo.local/backend/internal/operations"
)

type AlternateFormEdit struct {
	OwnerID, Key, FormID, Text string
	SessionHash                [32]byte
	Expected                   []operations.Head
}

// EditAlternateForm is an internal mutation slice. The live replace-forms API
// requires a preview and complete multi-form validation before it can be enabled.
func (r MutationRunner) EditAlternateForm(ctx context.Context, verifierKey []byte, input AlternateFormEdit) (operations.Outcome, error) {
	if !operations.ValidID(input.FormID) {
		return operations.Outcome{}, operations.ErrInvalid
	}
	text, err := normalization.Canonical(input.Text)
	if err != nil {
		return operations.Outcome{}, err
	}
	heads := slices.Clone(input.Expected)
	slices.SortFunc(heads, func(a, b operations.Head) int { return strings.Compare(a.SubjectID, b.SubjectID) })
	canonical, err := json.Marshal(struct {
		Text  string
		Heads []operations.Head
	}{text, heads})
	if err != nil {
		return operations.Outcome{}, err
	}
	request := operations.Request{
		OwnerID: input.OwnerID, SessionHash: input.SessionHash, Key: input.Key,
		Method: "PATCH", Path: "/internal/alternate-forms/" + input.FormID, Kind: "edit_alternate_form",
		Canonical: canonical, Expected: heads,
	}

	var before alternateFormState
	var after history.Form
	var finalHead string
	service := operations.Service{Runner: r, Key: verifierKey}
	return service.Execute(ctx, request, operations.Work{
		RequiredHeads: func(ctx context.Context, tx operations.Tx) ([]operations.Head, error) {
			var err error
			before, err = readAlternateForm(ctx, tx.(MutationTx).tx, input.FormID)
			if err != nil {
				return nil, err
			}
			return []operations.Head{
				{SubjectID: before.form.ID, RevisionID: before.formHead},
				{SubjectID: before.form.ItemID, RevisionID: before.itemHead},
			}, nil
		},
		Apply: func(ctx context.Context, tx operations.Tx, now time.Time) (operations.Outcome, error) {
			db := tx.(MutationTx).tx
			var err error
			after, err = forms.EditDirectForm(before.form, text, before.siblings)
			if err != nil {
				return operations.Outcome{}, err
			}
			op, err := uuid.NewRandom()
			if err != nil {
				return operations.Outcome{}, err
			}
			out := operations.Outcome{
				OperationID: op.String(), AffectedHeads: []operations.Head{},
				CreatedIDs: []string{}, UpdatedIDs: []string{}, RetiredIDs: []string{}, RemovedIDs: []string{},
			}
			finalHead = before.formHead
			if before.form.Text == after.Text {
				out.NoChange = true
				return out, nil
			}
			change, err := uuid.NewRandom()
			if err != nil {
				return operations.Outcome{}, err
			}
			revision, err := uuid.NewRandom()
			if err != nil {
				return operations.Outcome{}, err
			}
			finalHead = revision.String()
			out.ChangeSetID = change.String()
			out.UpdatedIDs = []string{after.ID}
			out.AffectedHeads = []operations.Head{{SubjectID: after.ID, RevisionID: finalHead}}
			if err := persistFormEdit(ctx, db, now, request.Kind, after, before.formHead, out.ChangeSetID, finalHead); err != nil {
				return operations.Outcome{}, err
			}
			return out, nil
		},
		ValidateFinal: func(ctx context.Context, tx operations.Tx) error {
			final, err := readAlternateForm(ctx, tx.(MutationTx).tx, input.FormID)
			if err != nil {
				return err
			}
			equal, err := history.EqualForm(after, final.form)
			if err != nil {
				return err
			}
			if !equal || final.formHead != finalHead || final.itemHead != before.itemHead {
				return operations.ErrConflict
			}
			return nil
		},
	})
}

type alternateFormState struct {
	form               history.Form
	formHead, itemHead string
	siblings           []string
}

func readAlternateForm(ctx context.Context, tx pgx.Tx, id string) (alternateFormState, error) {
	var state alternateFormState
	state.form.ID = id
	var ownerOrigins []string
	err := tx.QueryRow(ctx, `
		SELECT f.item_id::text, f.text, fh.revision_id::text, ih.revision_id::text,
		       ARRAY(SELECT o.origin_id::text FROM pvo.live_content_origin o
		             WHERE o.container_id = f.id AND o.component_key = 'owner'),
		       ARRAY(SELECT o.origin_id::text FROM pvo.live_content_origin o
		             WHERE o.container_id = f.id AND o.component_key = 'text'),
		       ARRAY(SELECT s.text FROM pvo.form s JOIN pvo.identity si ON si.id = s.id
		             WHERE s.item_id = f.item_id AND s.id <> f.id AND si.disposition = 'live')
		FROM pvo.form f
		JOIN pvo.knowledge_item k ON k.id = f.item_id
		JOIN pvo.knowledge_node n ON n.id = k.id
		JOIN pvo.identity fi ON fi.id = f.id
		JOIN pvo.identity ki ON ki.id = k.id
		JOIN pvo.revision_head fh ON fh.subject_id = f.id
		JOIN pvo.revision fr ON fr.id = fh.revision_id AND fr.subject_id = f.id
		JOIN pvo.revision_head ih ON ih.subject_id = k.id
		WHERE f.id = $1 AND f.id <> k.canonical_form_id AND n.own_state = 'active'
		  AND fr.retention IN ('complete', 'marker')
		  AND fi.kind = 'form' AND fi.disposition = 'live'
		  AND ki.kind = 'item' AND ki.disposition = 'live'`, id).
		Scan(&state.form.ItemID, &state.form.Text, &state.formHead, &state.itemHead,
			&ownerOrigins, &state.form.Origins, &state.siblings)
	if errors.Is(err, pgx.ErrNoRows) {
		return state, operations.ErrConflict
	}
	if err != nil {
		return state, err
	}
	if !slices.Equal(ownerOrigins, []string{state.form.ItemID}) {
		return state, history.ErrInvalidForm
	}
	return state, nil
}

func persistFormEdit(ctx context.Context, tx pgx.Tx, now time.Time, kind string, form history.Form, previous, change, revision string) error {
	components, err := history.FormComponents(form)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO pvo.change_set (id, operation_kind, committed_at) VALUES ($1, $2, $3)`, change, kind, now); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO pvo.revision (id, subject_id, predecessor_id, change_set_id, recorded_at, retention)
		VALUES ($1, $2, $3, $4, $5, 'complete')`, revision, form.ID, previous, change, now); err != nil {
		return err
	}
	for _, component := range components {
		if _, err := tx.Exec(ctx, `
			INSERT INTO pvo.revision_component (revision_id, component_key, component_kind, component_state, retained_value)
			VALUES ($1, $2, $3, 'retained', $4)`, revision, component.Key, component.Kind, component.Value); err != nil {
			return err
		}
		for _, origin := range component.Origins {
			if _, err := tx.Exec(ctx, `
				INSERT INTO pvo.revision_component_origin (revision_id, component_key, origin_id)
				VALUES ($1, $2, $3)`, revision, component.Key, origin); err != nil {
				return err
			}
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE pvo.form SET text = $2 WHERE id = $1`, form.ID, form.Text); err != nil {
		return err
	}
	tag, err := tx.Exec(ctx, `
		UPDATE pvo.revision_head SET revision_id = $3 WHERE subject_id = $1 AND revision_id = $2`,
		form.ID, previous, revision)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return operations.ErrConflict
	}
	return nil
}
