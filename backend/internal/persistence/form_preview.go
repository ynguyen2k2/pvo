package persistence

import (
	"context"
	"errors"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"pvo.local/backend/internal/access"
	"pvo.local/backend/internal/forms"
	"pvo.local/backend/internal/normalization"
	"pvo.local/backend/internal/operations"
)

type FormPreviewReader struct{ Pool *pgxpool.Pool }

type FormReplacementDraft struct {
	OwnerID, ItemID, LanguageID, OriginalText string
	SessionHash                               [32]byte
	Forms                                     []forms.FormInput
	Expected                                  []operations.Head
}

// Preview uses one read-only snapshot for authorization, the owned forms, and
// identity candidates. It neither stages a plan nor issues a confirmation token.
func (r FormPreviewReader) Preview(ctx context.Context, draft FormReplacementDraft) (forms.ReplacementPreview, error) {
	if !operations.ValidID(draft.ItemID) || !operations.ValidID(draft.LanguageID) ||
		utf8.RuneCountInString(draft.OriginalText) > 65536 {
		return forms.ReplacementPreview{}, operations.ErrInvalid
	}
	if _, err := normalization.Canonical(draft.OriginalText); err != nil {
		return forms.ReplacementPreview{}, err
	}
	var preview forms.ReplacementPreview
	err := pgx.BeginTxFunc(ctx, r.Pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly},
		func(tx pgx.Tx) error {
			if err := authorizeFormPreview(ctx, tx, draft.OwnerID, draft.SessionHash); err != nil {
				return err
			}
			current, heads, err := readReplacementState(ctx, tx, draft.ItemID, draft.LanguageID)
			if err != nil {
				return err
			}
			preview, err = forms.PreviewReplacement(current, draft.Forms, heads, draft.Expected)
			if err != nil {
				return err
			}
			return addFormIdentityCandidates(ctx, tx, draft.ItemID, draft.LanguageID, &preview)
		})
	if err != nil {
		return forms.ReplacementPreview{}, err
	}
	return preview, nil
}

func authorizeFormPreview(ctx context.Context, tx pgx.Tx, ownerID string, tokenHash [32]byte) error {
	if !operations.ValidID(ownerID) {
		return access.ErrDenied
	}
	var authorized bool
	err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM pvo_ops.owner_account a JOIN pvo_ops.session s ON s.owner_id = a.id
			WHERE a.id = $1 AND s.token_hash = $2 AND a.enabled
			  AND s.credential_version = a.credential_version AND s.revoked_at IS NULL
			  AND statement_timestamp() < s.expires_at
			  AND statement_timestamp() < s.last_seen_at + interval '24 hours'
		)`, ownerID, tokenHash[:]).Scan(&authorized)
	if err == nil && !authorized {
		return access.ErrDenied
	}
	return err
}

func readReplacementState(ctx context.Context, tx pgx.Tx, itemID, languageID string) ([]forms.CurrentForm, []operations.Head, error) {
	var itemHead, canonicalID string
	err := tx.QueryRow(ctx, `
		SELECT h.revision_id::text, k.canonical_form_id::text
		FROM pvo.knowledge_item k JOIN pvo.knowledge_node n ON n.id = k.id
		JOIN pvo.identity i ON i.id = k.id JOIN pvo.revision_head h ON h.subject_id = k.id
		WHERE k.id = $1 AND k.language_id = $2 AND n.own_state = 'active'
		  AND i.kind = 'item' AND i.disposition = 'live'`, itemID, languageID).Scan(&itemHead, &canonicalID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, operations.ErrConflict
	}
	if err != nil {
		return nil, nil, err
	}
	rows, err := tx.Query(ctx, `
		SELECT f.id::text, f.text, h.revision_id::text, i.kind = 'form' AND i.disposition = 'live',
		       ARRAY(SELECT o.origin_id::text FROM pvo.live_content_origin o
		             WHERE o.container_id = f.id AND o.component_key = 'owner'),
		       ARRAY(SELECT o.origin_id::text FROM pvo.live_content_origin o
		             WHERE o.container_id = f.id AND o.component_key = 'text'),
		       EXISTS (SELECT 1 FROM pvo.live_content_origin o WHERE o.origin_id = f.id AND o.container_id <> f.id)
		FROM pvo.form f JOIN pvo.identity i ON i.id = f.id
		LEFT JOIN pvo.revision_head h ON h.subject_id = f.id
		WHERE f.item_id = $1 ORDER BY f.id`, itemID)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	var current []forms.CurrentForm
	heads := []operations.Head{{SubjectID: itemID, RevisionID: itemHead}}
	for rows.Next() {
		var form forms.CurrentForm
		var head *string
		var live bool
		var ownerOrigins, textOrigins []string
		if err := rows.Scan(&form.ID, &form.Text, &head, &live, &ownerOrigins, &textOrigins, &form.HasLiveDependents); err != nil {
			return nil, nil, err
		}
		if head == nil || !live {
			return nil, nil, operations.ErrConflict
		}
		form.Canonical = form.ID == canonicalID
		form.DirectLineage = len(ownerOrigins) == 1 && ownerOrigins[0] == itemID && len(textOrigins) == 2 &&
			((textOrigins[0] == itemID && textOrigins[1] == form.ID) || (textOrigins[0] == form.ID && textOrigins[1] == itemID))
		current = append(current, form)
		heads = append(heads, operations.Head{SubjectID: form.ID, RevisionID: *head})
	}
	return current, heads, rows.Err()
}

func addFormIdentityCandidates(ctx context.Context, tx pgx.Tx, itemID, languageID string, preview *forms.ReplacementPreview) error {
	var texts []string
	for _, change := range preview.Changes {
		if change.Action == forms.CreateForm || (change.Action == forms.UpdateForm &&
			(change.Before.Text != change.After.Text || change.After.Canonical)) {
			texts = append(texts, change.After.Text)
		}
	}
	if len(texts) == 0 {
		return nil
	}
	rows, err := tx.Query(ctx, `
		SELECT f.item_id::text, f.id::text, f.text
		FROM pvo.form f JOIN pvo.knowledge_item k ON k.id = f.item_id
		JOIN pvo.knowledge_node n ON n.id = k.id
		JOIN pvo.identity fi ON fi.id = f.id JOIN pvo.identity ki ON ki.id = k.id
		WHERE f.item_id <> $1 AND k.language_id = $2
		  AND fi.kind = 'form' AND fi.disposition = 'live'
		  AND ki.kind = 'item' AND ki.disposition = 'live' AND n.own_state IN ('active', 'archived')
		  AND lower(f.text) = ANY(ARRAY(SELECT lower(text) FROM unnest($3::text[]) AS t(text)))
		ORDER BY f.item_id, f.id LIMIT 101`, itemID, languageID, texts)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		if len(preview.Candidates) == 100 {
			preview.CandidatesTruncated = true
			break
		}
		var candidate forms.IdentityCandidate
		if err := rows.Scan(&candidate.ItemID, &candidate.FormID, &candidate.Text); err != nil {
			return err
		}
		preview.Candidates = append(preview.Candidates, candidate)
	}
	if len(preview.Candidates) > 0 {
		preview.Blockers = append(preview.Blockers, forms.ReplacementBlocker{Reason: "identity_review_required"})
	}
	return rows.Err()
}
