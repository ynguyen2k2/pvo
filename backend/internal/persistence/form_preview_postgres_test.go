package persistence

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"pvo.local/backend/internal/access"
	"pvo.local/backend/internal/forms"
	"pvo.local/backend/internal/normalization"
	"pvo.local/backend/internal/operations"
)

func checkFormReplacementPreview(t *testing.T, ctx context.Context, pool *pgxpool.Pool, session [32]byte, item, alternate operations.Head) {
	t.Helper()
	const canonical = "20000000-0000-4000-8000-000000000005"
	const otherForm = "20000000-0000-4000-8000-000000000006"
	var language string
	if err := pool.QueryRow(ctx, "SELECT language_id::text FROM pvo.knowledge_item WHERE id = $1", item.SubjectID).Scan(&language); err != nil {
		t.Fatal(err)
	}
	reader := FormPreviewReader{Pool: pool}
	draft := FormReplacementDraft{
		OwnerID: mutationOwner, ItemID: item.SubjectID, LanguageID: language,
		OriginalText: "Synthetic original text", SessionHash: session,
		Expected: []operations.Head{item, alternate,
			{SubjectID: canonical, RevisionID: "20000000-0000-4000-8000-000000000105"}},
		Forms: []forms.FormInput{
			{ID: canonical, Text: "Synthetic café", Canonical: true},
			{ID: alternate.SubjectID, Text: "  Synthetic  revised "},
			{Text: "Xin chào."},
		},
	}
	snapshot := formPreviewSnapshot(t, ctx, pool)
	preview, err := reader.Preview(ctx, draft)
	if err != nil || len(preview.Changes) != 3 || len(preview.Blockers) != 0 || len(preview.Candidates) != 0 ||
		operations.MatchExpectedHeads(preview.Expected, draft.Expected) != nil {
		t.Fatalf("ordinary replacement preview = %+v, %v", preview, err)
	}
	if preview.Changes[0].Action != forms.RetainForm || preview.Changes[1].Action != forms.UpdateForm ||
		preview.Changes[1].After.Text != "Synthetic revised" || preview.Changes[2].Action != forms.CreateForm {
		t.Fatalf("incorrect replacement effects: %+v", preview.Changes)
	}

	switchCanonical := draft
	switchCanonical.Forms = []forms.FormInput{{ID: alternate.SubjectID, Text: "Synthetic alternate", Canonical: true}}
	preview, err = reader.Preview(ctx, switchCanonical)
	if err != nil || len(preview.Changes) != 2 || len(preview.Blockers) != 0 ||
		preview.Changes[0].Action != forms.UpdateForm || !preview.Changes[0].After.Canonical ||
		preview.Changes[1].Action != forms.RetireForm || preview.Changes[1].Before.ID != canonical {
		t.Fatalf("canonical switch preview = %+v, %v", preview, err)
	}

	identityReview := switchCanonical
	identityReview.Forms = []forms.FormInput{{Text: " synthetic cafe\u0301 ", Canonical: true}}
	preview, err = reader.Preview(ctx, identityReview)
	if err != nil || len(preview.Candidates) != 1 || preview.Candidates[0].FormID != otherForm ||
		preview.CandidatesTruncated || !slices.ContainsFunc(preview.Blockers, func(b forms.ReplacementBlocker) bool {
		return b.Reason == "identity_review_required"
	}) {
		t.Fatalf("identity review preview = %+v, %v", preview, err)
	}

	for _, test := range []struct {
		name   string
		change func(*FormReplacementDraft)
		want   error
	}{
		{"zero canonical", func(d *FormReplacementDraft) { d.Forms[0].Canonical = false }, forms.ErrCanonicalCount},
		{"two canonical", func(d *FormReplacementDraft) { d.Forms[1].Canonical = true }, forms.ErrCanonicalCount},
		{"normalized duplicate", func(d *FormReplacementDraft) { d.Forms[2].Text = " Synthetic cafe\u0301 " }, forms.ErrDuplicateFormText},
		{"duplicate form ID", func(d *FormReplacementDraft) { d.Forms[2].ID = canonical }, operations.ErrInvalid},
		{"foreign form ID", func(d *FormReplacementDraft) { d.Forms[2].ID = otherForm }, forms.ErrFormOwnership},
		{"blank text", func(d *FormReplacementDraft) { d.Forms[2].Text = " \n " }, normalization.ErrInvalidText},
		{"missing head", func(d *FormReplacementDraft) { d.Expected = d.Expected[:2] }, operations.ErrConflict},
		{"stale head", func(d *FormReplacementDraft) { d.Expected[1].RevisionID = item.RevisionID }, operations.ErrConflict},
		{"wrong language", func(d *FormReplacementDraft) { d.LanguageID = item.SubjectID }, operations.ErrConflict},
		{"invalid session", func(d *FormReplacementDraft) { d.SessionHash = [32]byte{} }, access.ErrDenied},
	} {
		t.Run(test.name, func(t *testing.T) {
			input := draft
			input.Forms = slices.Clone(draft.Forms)
			input.Expected = slices.Clone(draft.Expected)
			test.change(&input)
			preview, err := reader.Preview(ctx, input)
			if !errors.Is(err, test.want) || len(preview.Changes) != 0 {
				t.Fatalf("preview = %+v, %v; want %v", preview, err, test.want)
			}
		})
	}
	if got := formPreviewSnapshot(t, ctx, pool); got != snapshot {
		t.Fatal("previews changed the item, forms, lineage, revisions, receipts or sessions")
	}

	// Give the alternate copied lineage and make an unrelated form depend on it.
	if _, err := pool.Exec(ctx, `
		INSERT INTO pvo.live_content_origin VALUES ($1, 'text', $2), ($2, 'text', $1)`,
		alternate.SubjectID, otherForm); err != nil {
		t.Fatal(err)
	}
	snapshot = formPreviewSnapshot(t, ctx, pool)
	blockedDraft := draft
	blockedDraft.Forms = draft.Forms[:1]
	preview, err = reader.Preview(ctx, blockedDraft)
	want := []forms.ReplacementBlocker{
		{FormID: alternate.SubjectID, Reason: "lineage_review_required"},
		{FormID: alternate.SubjectID, Reason: "dependent_content_requires_review"},
	}
	if err != nil || !slices.Equal(preview.Blockers, want) || len(preview.Changes) != 2 || preview.Changes[1].Action != forms.RetireForm {
		t.Fatalf("dependent retirement preview = %+v, %v; want blockers %+v", preview, err, want)
	}
	if got := formPreviewSnapshot(t, ctx, pool); got != snapshot {
		t.Fatal("blocked preview changed the snapshot")
	}
	if _, err := pool.Exec(ctx, `
		DELETE FROM pvo.live_content_origin WHERE component_key = 'text'
		AND ((container_id = $1 AND origin_id = $2) OR (container_id = $2 AND origin_id = $1))`,
		alternate.SubjectID, otherForm); err != nil {
		t.Fatal(err)
	}
	t.Log("Verified normalized form effects, canonical switch, independent identity review, lineage and dependency blockers, and unchanged database fingerprints.")
}

func formPreviewSnapshot(t *testing.T, ctx context.Context, pool *pgxpool.Pool) string {
	t.Helper()
	var fingerprint string
	if err := pool.QueryRow(ctx, `
		SELECT md5(jsonb_build_array(
			(SELECT jsonb_agg(to_jsonb(t) ORDER BY id) FROM pvo.knowledge_item t),
			(SELECT jsonb_agg(to_jsonb(t) ORDER BY id) FROM pvo.form t),
			(SELECT jsonb_agg(to_jsonb(t) ORDER BY container_id, component_key, origin_id) FROM pvo.live_content_origin t),
			(SELECT jsonb_agg(to_jsonb(t) ORDER BY subject_id) FROM pvo.revision_head t),
			(SELECT jsonb_agg(to_jsonb(t) ORDER BY id) FROM pvo.revision t),
			(SELECT jsonb_agg(to_jsonb(t) ORDER BY revision_id, component_key) FROM pvo.revision_component t),
			(SELECT jsonb_agg(to_jsonb(t) ORDER BY revision_id, component_key, origin_id) FROM pvo.revision_component_origin t),
			(SELECT jsonb_agg(to_jsonb(t) ORDER BY id) FROM pvo.change_set t),
			(SELECT jsonb_agg(to_jsonb(t) ORDER BY owner_id, idempotency_key) FROM pvo_ops.operation_receipt t),
			(SELECT jsonb_agg(to_jsonb(t) ORDER BY token_hash) FROM pvo_ops.session t)
		)::text)`).Scan(&fingerprint); err != nil {
		t.Fatal(err)
	}
	return fingerprint
}
