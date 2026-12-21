package persistence

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"pvo.local/backend/internal/forms"
	"pvo.local/backend/internal/generated/api"
	"pvo.local/backend/internal/history"
	"pvo.local/backend/internal/normalization"
	"pvo.local/backend/internal/operations"
)

func checkAlternateFormEdit(t *testing.T, ctx context.Context, pool *pgxpool.Pool, runner MutationRunner,
	verifierKey []byte, now time.Time, session [32]byte, httpReceipts receiptHTTP) {
	t.Helper()
	const (
		item             = "20000000-0000-4000-8000-000000000001"
		itemHead         = "20000000-0000-4000-8000-000000000101"
		form             = "20000000-0000-4000-8000-000000000014"
		firstHead        = "20000000-0000-4000-8000-000000000114"
		initialChangeSet = "20000000-0000-4000-8000-000000000150"
		copied           = "20000000-0000-4000-8000-000000000006"
	)
	if err := Write(ctx, pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
		INSERT INTO pvo.identity VALUES ('20000000-0000-4000-8000-000000000014', 'form', 'live');
		INSERT INTO pvo.form VALUES ('20000000-0000-4000-8000-000000000014', '20000000-0000-4000-8000-000000000001', 'Synthetic alternate');
		INSERT INTO pvo.live_content_origin VALUES
		  ('20000000-0000-4000-8000-000000000014', 'owner', '20000000-0000-4000-8000-000000000001'),
		  ('20000000-0000-4000-8000-000000000014', 'text', '20000000-0000-4000-8000-000000000001'),
		  ('20000000-0000-4000-8000-000000000014', 'text', '20000000-0000-4000-8000-000000000014');`); err != nil {
			return err
		}
		_, err := (MutationTx{tx}).RecordFormHistory(ctx, form, "", firstHead, initialChangeSet,
			"fixture_form_initial", time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
		return err
	}); err != nil {
		t.Fatal(err)
	}
	t.Run("replacement_preview", func(t *testing.T) {
		checkFormReplacementPreview(t, ctx, pool, session,
			operations.Head{SubjectID: item, RevisionID: itemHead},
			operations.Head{SubjectID: form, RevisionID: firstHead})
	})
	edit := func(sequence int, head, text string) AlternateFormEdit {
		return AlternateFormEdit{
			OwnerID: mutationOwner, SessionHash: session, FormID: form, Text: text,
			Key:      fmt.Sprintf("%s_%032x", now.UTC().Format(operations.KeyLayout), sequence),
			Expected: []operations.Head{{SubjectID: form, RevisionID: head}, {SubjectID: item, RevisionID: itemHead}},
		}
	}
	checkError := func(input AlternateFormEdit, want error) {
		t.Helper()
		if out, err := runner.EditAlternateForm(ctx, verifierKey, input); !errors.Is(err, want) || out.OperationID != "" {
			t.Fatalf("form edit outcome = %+v, %v; want %v", out, err, want)
		}
	}
	checkError(edit(10, firstHead, " \r\n "), normalization.ErrInvalidText)
	checkError(edit(11, firstHead, " Synthetic  cafe\u0301 "), forms.ErrDuplicateFormText)
	checkError(edit(12, itemHead, "Synthetic stale edit"), operations.ErrConflict)
	canonical := edit(13, firstHead, "Synthetic canonical edit")
	canonical.FormID = "20000000-0000-4000-8000-000000000005"
	checkError(canonical, operations.ErrConflict)
	if _, err := pool.Exec(ctx, "INSERT INTO pvo.live_content_origin VALUES ($1, 'text', $2)", form, copied); err != nil {
		t.Fatal(err)
	}
	checkError(edit(14, firstHead, "Synthetic copied edit"), history.ErrInvalidForm)
	if _, err := pool.Exec(ctx, "DELETE FROM pvo.live_content_origin WHERE container_id = $1 AND origin_id = $2", form, copied); err != nil {
		t.Fatal(err)
	}
	setPredecessorText := func(value string) {
		if _, err := pool.Exec(ctx, `
			UPDATE pvo.revision_component SET retained_value = jsonb_build_object('version', 1, 'text', $2::text)
			WHERE revision_id = $1 AND component_key = 'text'`, firstHead, value); err != nil {
			t.Fatal(err)
		}
	}
	setPredecessorText("Synthetic stale history.")
	mismatched := edit(18, firstHead, "Synthetic edit over inconsistent history.")
	checkError(mismatched, history.ErrIncompleteHistory)
	checkError(edit(19, firstHead, "Synthetic alternate"), history.ErrIncompleteHistory)
	setPredecessorText("Synthetic alternate")
	httpReceipts.check(t, mismatched.Key, "")
	checkFormEditCounts(t, ctx, pool, form, 1, 0, 0)
	t.Log("Rejected a typed predecessor that disagreed with live text, including a no-change request.")
	t.Log("Rejected blank text, a normalized sibling duplicate, a stale head, a canonical form edit and copied lineage before persistence.")

	const normalized = "Synthetic café\nXin chào."
	input := edit(15, firstHead, "  Synthetic  cafe\u0301\r\n Xin chào. \r\n")
	out, err := runner.EditAlternateForm(ctx, verifierKey, input)
	if err != nil || out.NoChange || len(out.AffectedHeads) != 1 {
		t.Fatalf("form edit outcome = %+v, %v", out, err)
	}
	revision := out.AffectedHeads[0].RevisionID
	response, raw := httpReceipts.call(t, http.MethodGet, "/receipts/"+input.Key, receiptTestOrigin, "")
	var receipt api.Receipt
	if err := json.Unmarshal(raw, &receipt); err != nil || response.StatusCode != http.StatusOK ||
		receipt.Key != input.Key || receipt.State != api.Committed || receipt.OperationId == nil ||
		receipt.OperationId.String() != out.OperationID || receipt.Outcome == nil ||
		receipt.Outcome.ChangeSetId == nil || receipt.Outcome.ChangeSetId.String() != out.ChangeSetID ||
		len(receipt.Outcome.AffectedHeads) != 1 || receipt.Outcome.AffectedHeads[0].SubjectId.String() != form ||
		receipt.Outcome.AffectedHeads[0].RevisionId.String() != revision {
		t.Fatalf("HTTPS receipt did not identify the committed form revision: status %d, error %v", response.StatusCode, err)
	}
	var persisted bool
	if err := pool.QueryRow(ctx, `
		SELECT f.text = $3 AND r.predecessor_id = $4 AND r.retention = 'complete'
		   AND r.change_set_id = $5 AND r.recorded_at = c.committed_at
		   AND owner.component_kind = 'form.owner.v1' AND owner.component_state = 'retained'
		   AND owner.retained_value = jsonb_build_object('version', 1, 'itemId', f.item_id)
		   AND text.component_kind = 'form.text.v1' AND text.component_state = 'retained'
		   AND text.retained_value = jsonb_build_object('version', 1, 'text', $3::text)
		   AND (SELECT array_agg(o.origin_id ORDER BY o.origin_id) FROM pvo.revision_component_origin o
		        WHERE o.revision_id = r.id AND o.component_key = 'owner') = ARRAY[f.item_id]
		   AND (SELECT array_agg(o.origin_id ORDER BY o.origin_id) FROM pvo.revision_component_origin o
		        WHERE o.revision_id = r.id AND o.component_key = 'text') = ARRAY[f.item_id, f.id]
		   AND (SELECT count(*) FROM pvo.revision_component x WHERE x.revision_id = r.id) = 2
		   AND (SELECT count(*) FROM pvo.live_content_origin o WHERE o.container_id = f.id) = 3
		   AND i.canonical_form_id <> f.id
		FROM pvo.form f JOIN pvo.knowledge_item i ON i.id = f.item_id
		JOIN pvo.revision_head h ON h.subject_id = f.id AND h.revision_id = $2
		JOIN pvo.revision r ON r.id = h.revision_id
		JOIN pvo.change_set c ON c.id = r.change_set_id
		JOIN pvo.revision_component owner ON owner.revision_id = r.id AND owner.component_key = 'owner'
		JOIN pvo.revision_component text ON text.revision_id = r.id AND text.component_key = 'text'
		WHERE f.id = $1`, form, revision, normalized, firstHead, out.ChangeSetID).Scan(&persisted); err != nil || !persisted {
		t.Fatalf("complete revision, head and lineage match = %t, %v", persisted, err)
	}
	replayed, err := runner.EditAlternateForm(ctx, verifierKey, input)
	if err != nil || replayed.OperationID != out.OperationID {
		t.Fatalf("same key replay = %+v, %v", replayed, err)
	}
	checkFormEditCounts(t, ctx, pool, form, 2, 1, 1)

	// Simulate a written successor whose typed text diverges before final validation.
	if _, err := pool.Exec(ctx, `
		CREATE FUNCTION pvo.fixture_diverge_form_revision() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN
		    NEW.retained_value := jsonb_build_object('version', 1, 'text', 'Synthetic divergent successor.');
		    RETURN NEW;
		END $$;
		CREATE TRIGGER fixture_diverge_form_revision BEFORE INSERT ON pvo.revision_component
		    FOR EACH ROW WHEN (NEW.component_kind = 'form.text.v1')
		    EXECUTE FUNCTION pvo.fixture_diverge_form_revision();`); err != nil {
		t.Fatal(err)
	}
	divergent := edit(20, revision, "Synthetic input before typed revision divergence.")
	checkError(divergent, history.ErrIncompleteHistory)
	if _, err := pool.Exec(ctx, `
		DROP TRIGGER fixture_diverge_form_revision ON pvo.revision_component;
		DROP FUNCTION pvo.fixture_diverge_form_revision();`); err != nil {
		t.Fatal(err)
	}
	httpReceipts.check(t, divergent.Key, "")
	checkFormEditCounts(t, ctx, pool, form, 2, 1, 1)
	t.Log("A divergent successor failed final validation and rolled back without a visible receipt.")

	// Force the next receipt insert to fail after the form and its revision have
	// been written. This index exists only inside the disposable test database.
	if _, err := pool.Exec(ctx, `
		CREATE UNIQUE INDEX fixture_form_receipt_once ON pvo_ops.operation_receipt (operation_kind)
		WHERE operation_kind = 'edit_alternate_form'`); err != nil {
		t.Fatal(err)
	}
	failed, writeErr := runner.EditAlternateForm(ctx, verifierKey, edit(17, revision, "Synthetic receipt failure"))
	if _, err := pool.Exec(ctx, "DROP INDEX pvo_ops.fixture_form_receipt_once"); err != nil {
		t.Fatal(err)
	}
	var pgErr *pgconn.PgError
	if !errors.As(writeErr, &pgErr) || pgErr.Code != "23505" ||
		pgErr.ConstraintName != "fixture_form_receipt_once" || failed.OperationID != "" {
		t.Fatalf("forced receipt failure = %+v, %v", failed, writeErr)
	}
	var originalHeadAndText bool
	if err := pool.QueryRow(ctx, `
		SELECT f.text = $3 AND h.revision_id = $2
		FROM pvo.form f JOIN pvo.revision_head h ON h.subject_id = f.id
		WHERE f.id = $1`, form, revision, normalized).Scan(&originalHeadAndText); err != nil || !originalHeadAndText {
		t.Fatalf("rollback preserved the live text and head = %t, %v", originalHeadAndText, err)
	}
	checkFormEditCounts(t, ctx, pool, form, 2, 1, 1)
	t.Log("A forced receipt insert failure rolled back the alternate-form edit, including the revision and head.")

	unchanged, err := runner.EditAlternateForm(ctx, verifierKey, edit(16, revision, normalized))
	if err != nil || !unchanged.NoChange || len(unchanged.AffectedHeads) != 0 {
		t.Fatalf("no-change outcome = %+v, %v", unchanged, err)
	}
	checkFormEditCounts(t, ctx, pool, form, 2, 1, 2)
	t.Log("Committed normalized Unicode, the typed revision and lineage, the new head and receipt. Replayed the receipt and verified no-change created no revision.")
}

func checkFormEditCounts(t *testing.T, ctx context.Context, pool *pgxpool.Pool, form string, revisions, changes, receipts int) {
	t.Helper()
	var actualRevisions, actualChanges, actualReceipts int
	err := pool.QueryRow(ctx, `
		SELECT (SELECT count(*) FROM pvo.revision WHERE subject_id = $1),
		       (SELECT count(*) FROM pvo.change_set WHERE operation_kind = 'edit_alternate_form'),
		       (SELECT count(*) FROM pvo_ops.operation_receipt WHERE operation_kind = 'edit_alternate_form')`, form).
		Scan(&actualRevisions, &actualChanges, &actualReceipts)
	if err != nil || actualRevisions != revisions || actualChanges != changes || actualReceipts != receipts {
		t.Fatalf("form revision/change set/receipt counts = %d/%d/%d, %v; want %d/%d/%d",
			actualRevisions, actualChanges, actualReceipts, err, revisions, changes, receipts)
	}
}
