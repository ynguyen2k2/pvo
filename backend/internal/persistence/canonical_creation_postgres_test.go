package persistence

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"pvo.local/backend/internal/history"
	"pvo.local/backend/internal/normalization"
	"pvo.local/backend/internal/operations"
)

const creationFixtureKind = "synthetic_canonical_item"

type canonicalCreationFixture struct {
	item, form, capture string
	itemHead, formHead  string
	changeSet, op       string
	language, original  string
	reviewed            []operations.Head
}

// The synthetic fixture uses exact matches and explicit review. Production
// preview, approximate matching and identity choices belong to M1.
func (f canonicalCreationFixture) work() operations.Work {
	var canonical string
	return operations.Work{
		RequiredHeads: func(ctx context.Context, tx operations.Tx) ([]operations.Head, error) {
			var err error
			canonical, err = normalization.Canonical(f.original)
			if err != nil {
				return nil, err
			}
			rows, err := tx.(MutationTx).tx.Query(ctx, `
				SELECT DISTINCT candidate.subject_id::text, h.revision_id::text
				FROM pvo.knowledge_item k JOIN pvo.knowledge_node n ON n.id = k.id
				JOIN pvo.identity i ON i.id = k.id AND i.kind = 'item' AND i.disposition = 'live'
				JOIN pvo.form f ON f.item_id = k.id
				JOIN pvo.identity fi ON fi.id = f.id AND fi.kind = 'form' AND fi.disposition = 'live'
				CROSS JOIN LATERAL (VALUES (k.id), (f.id)) AS candidate(subject_id)
				LEFT JOIN pvo.revision_head h ON h.subject_id = candidate.subject_id
				WHERE k.language_id = $1 AND n.own_state IN ('active', 'archived')
				  AND f.text COLLATE "C" = $2`, f.language, canonical)
			if err != nil {
				return nil, err
			}
			heads, err := pgx.CollectRows(rows, pgx.RowToStructByPos[operations.Head])
			if err != nil {
				return nil, err
			}
			return heads, operations.MatchExpectedHeads(heads, f.reviewed)
		},
		Apply: func(ctx context.Context, tx operations.Tx, now time.Time) (operations.Outcome, error) {
			m := tx.(MutationTx)
			affected, err := m.recordAggregateRevisions(ctx, []aggregateRevisionTarget{{
				Kind: "item", SubjectID: f.item, RevisionID: f.itemHead,
			}}, f.changeSet, creationFixtureKind, now, func() error {
				for _, insert := range []struct {
					query string
					args  []any
				}{
					{"INSERT INTO pvo.identity VALUES ($1, 'item', 'live'), ($2, 'form', 'live'), ($3, 'capture', 'live')", []any{f.item, f.form, f.capture}},
					{"INSERT INTO pvo.knowledge_node (id, own_state) VALUES ($1, 'active')", []any{f.item}},
					{"INSERT INTO pvo.knowledge_item (id, language_id, canonical_form_id) VALUES ($1, $2, $3)", []any{f.item, f.language, f.form}},
					{"INSERT INTO pvo.form (id, item_id, text) VALUES ($1, $2, $3)", []any{f.form, f.item, canonical}},
					{"INSERT INTO pvo.capture_record (id, item_id, original_text, captured_at) VALUES ($1, $2, $3, $4)", []any{f.capture, f.item, f.original, now}},
					{`INSERT INTO pvo.live_content_origin VALUES
						($1, 'owner', $2), ($1, 'text', $1), ($1, 'text', $2),
						($3, 'original_text', $2), ($3, 'original_text', $3)`, []any{f.form, f.item, f.capture}},
				} {
					if _, err := m.tx.Exec(ctx, insert.query, insert.args...); err != nil {
						return err
					}
				}
				_, err := m.RecordFormHistory(ctx, f.form, "", f.formHead, f.changeSet, creationFixtureKind, now)
				return err
			})
			if err != nil {
				return operations.Outcome{}, err
			}
			return operations.Outcome{
				OperationID: f.op, ChangeSetID: f.changeSet,
				AffectedHeads: append(affected, operations.Head{SubjectID: f.form, RevisionID: f.formHead}),
				CreatedIDs:    []string{f.item, f.form, f.capture}, UpdatedIDs: []string{}, RetiredIDs: []string{}, RemovedIDs: []string{},
			}, nil
		},
		ValidateFinal: func(ctx context.Context, tx operations.Tx) error {
			store := formHistoryStore{tx.(MutationTx).tx}
			live, err := store.LoadLiveForm(ctx, f.form)
			if err != nil {
				return err
			}
			head, err := store.LoadFormHead(ctx, f.form)
			if err != nil {
				return err
			}
			if live.ItemID != f.item || live.Text != canonical || head == nil || head.ID != f.formHead {
				return history.ErrIncompleteHistory
			}
			return history.ValidateFormHead(live, head)
		},
	}
}

func checkCanonicalItemCreation(t *testing.T, ctx context.Context, pool *pgxpool.Pool, service operations.Service,
	now time.Time, a, b [32]byte, httpReceipts receiptHTTP) {
	t.Helper()
	newFixture := func(languageCode, raw string) canonicalCreationFixture {
		t.Helper()
		f := canonicalCreationFixture{item: testUUID(t), form: testUUID(t), capture: testUUID(t),
			itemHead: testUUID(t), formHead: testUUID(t), changeSet: testUUID(t), op: testUUID(t), original: raw}
		if err := pool.QueryRow(ctx, "SELECT id::text FROM pvo.language WHERE code = $1", languageCode).Scan(&f.language); err != nil {
			t.Fatalf("fixture language %s: %v", languageCode, err)
		}
		return f
	}
	request := func(seq int, token [32]byte, f canonicalCreationFixture) operations.Request {
		t.Helper()
		raw, err := json.Marshal([]any{creationFixtureKind, f.language, f.original, f.reviewed})
		if err != nil {
			t.Fatal(err)
		}
		return operations.Request{OwnerID: mutationOwner, SessionHash: token, Kind: creationFixtureKind,
			Key:    fmt.Sprintf("%s_%032x", now.UTC().Format(operations.KeyLayout), seq),
			Method: "POST", Path: "/fixture/canonical-items", Canonical: raw, Expected: f.reviewed}
	}
	const original = "\r\n\tSynthetic  concurrent\tcafe\u0301  \r\n"
	const canonical = "Synthetic concurrent café"
	winner, contender := newFixture("en", original), newFixture("en", canonical)
	create, duplicate := request(40, a, winner), request(41, b, contender)
	winnerWork := winner.work()
	apply := winnerWork.Apply
	entered, release := make(chan struct{}), make(chan struct{})
	defer func() {
		select {
		case <-release:
		default:
			close(release)
		}
	}()
	winnerWork.Apply = func(ctx context.Context, tx operations.Tx, now time.Time) (operations.Outcome, error) {
		close(entered)
		select {
		case <-release:
			return apply(ctx, tx, now)
		case <-ctx.Done():
			return operations.Outcome{}, ctx.Err()
		}
	}
	type result struct {
		out operations.Outcome
		err error
	}
	won, lost := make(chan result, 1), make(chan result, 1)
	go func() {
		out, err := service.Execute(ctx, create, winnerWork)
		won <- result{out, err}
	}()
	select {
	case <-entered:
	case result := <-won:
		t.Fatalf("winner stopped before applying: %v", result.err)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	go func() {
		out, err := service.Execute(ctx, duplicate, contender.work())
		lost <- result{out, err}
	}()
	waitForMutationLock(t, ctx, pool)
	close(release)
	first, rejected := <-won, <-lost
	if first.err != nil || first.out.OperationID != winner.op || len(first.out.AffectedHeads) != 2 {
		t.Fatalf("canonical creation did not commit both heads: %v", first.err)
	}
	if !errors.Is(rejected.err, operations.ErrConflict) || rejected.out.OperationID != "" {
		t.Fatalf("unreviewed duplicate decision did not conflict: %v", rejected.err)
	}
	assertCanonicalFixtureAbsent(t, ctx, pool, contender)
	assertCanonicalFixtureCommitted(t, ctx, pool, winner, canonical)
	httpReceipts.check(t, create.Key, winner.op, first.out.AffectedHeads...)
	httpReceipts.check(t, duplicate.Key, "")

	replay := winner.work()
	replay.Apply = func(context.Context, operations.Tx, time.Time) (operations.Outcome, error) {
		return operations.Outcome{}, errors.New("same-key replay attempted to create another item")
	}
	replayed, err := service.Execute(ctx, create, replay)
	if err != nil || !reflect.DeepEqual(replayed, first.out) {
		t.Fatalf("same-key retry failed to replay grouped creation: %v", err)
	}

	contender.reviewed = first.out.AffectedHeads
	distinct := request(42, b, contender)
	separate, err := service.Execute(ctx, distinct, contender.work())
	if err != nil {
		t.Fatalf("explicitly reviewed distinct identity: %v", err)
	}
	assertCanonicalFixtureCommitted(t, ctx, pool, contender, canonical)
	httpReceipts.check(t, distinct.Key, contender.op, separate.AffectedHeads...)
	otherLanguage := newFixture("vi", canonical)
	if _, err := service.Execute(ctx, request(43, a, otherLanguage), otherLanguage.work()); err != nil {
		t.Fatalf("matching text in another language should not require review: %v", err)
	}
	assertCanonicalFixtureCommitted(t, ctx, pool, otherLanguage, canonical)

	failed := newFixture("en", "Synthetic failed canonical item.")
	failedRequest := request(44, a, failed)
	work := failed.work()
	injected := errors.New("synthetic final-state rejection")
	work.ValidateFinal = func(context.Context, operations.Tx) error { return injected }
	if out, err := service.Execute(ctx, failedRequest, work); !errors.Is(err, injected) || out.OperationID != "" {
		t.Fatalf("failed creation returned unexpected result: %v", err)
	}
	assertCanonicalFixtureAbsent(t, ctx, pool, failed)
	httpReceipts.check(t, failedRequest.Key, "")
	t.Log("Two PostgreSQL sessions verified normalized creation, concurrent duplicate review and explicit distinct identities, replay and rollback.")
}

func assertCanonicalFixtureAbsent(t *testing.T, ctx context.Context, pool *pgxpool.Pool, f canonicalCreationFixture) {
	t.Helper()
	var exists bool
	if err := pool.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM pvo.identity WHERE id IN ($1, $2, $3))
			OR EXISTS (SELECT 1 FROM pvo.change_set WHERE id = $4)`,
		f.item, f.form, f.capture, f.changeSet).Scan(&exists); err != nil || exists {
		t.Fatalf("failed creation left data or a change set: %v", err)
	}
}

func assertCanonicalFixtureCommitted(t *testing.T, ctx context.Context, pool *pgxpool.Pool, f canonicalCreationFixture, canonical string) {
	t.Helper()
	var valid bool
	err := pool.QueryRow(ctx, `
		SELECT k.language_id = $2 AND f.text = $3 AND c.original_text = $4
			AND ih.revision_id = $5 AND fh.revision_id = $6
			AND ir.predecessor_id IS NULL AND fr.predecessor_id IS NULL
			AND ir.change_set_id = $7 AND fr.change_set_id = $7
			AND ir.retention = 'complete' AND fr.retention = 'complete'
			AND ir.recorded_at = cs.committed_at AND fr.recorded_at = cs.committed_at
			AND owned.retained_value = jsonb_build_object('version',1,'text',c.original_text)
			AND independent.retained_value = jsonb_build_object('version',1,'text',f.text)
			AND (SELECT count(*) FROM pvo.revision_component_origin
				WHERE revision_id = ir.id AND component_key = owned.component_key AND origin_id IN (k.id, c.id)) = 2
			AND (SELECT count(*) FROM pvo.revision_component_origin
				WHERE revision_id = fr.id AND component_key = 'text' AND origin_id IN (k.id, f.id)) = 2
		FROM pvo.knowledge_item k
		JOIN pvo.form f ON f.id = k.canonical_form_id AND f.item_id = k.id
		JOIN pvo.capture_record c ON c.item_id = k.id AND c.id = $8
		JOIN pvo.revision_head ih ON ih.subject_id = k.id
		JOIN pvo.revision_head fh ON fh.subject_id = f.id
		JOIN pvo.revision ir ON ir.id = ih.revision_id AND ir.subject_id = k.id
		JOIN pvo.revision fr ON fr.id = fh.revision_id AND fr.subject_id = f.id
		JOIN pvo.change_set cs ON cs.id = ir.change_set_id
		JOIN pvo.revision_component owned ON owned.revision_id = ir.id AND owned.component_key = 'capture:' || c.id::text || ':original_text'
		JOIN pvo.revision_component independent ON independent.revision_id = fr.id AND independent.component_key = 'text'
		WHERE k.id = $1 AND f.id = $9`,
		f.item, f.language, canonical, f.original, f.itemHead, f.formHead, f.changeSet, f.capture, f.form).Scan(&valid)
	if err != nil || !valid {
		t.Fatalf("creation did not preserve canonical ownership, exact capture, grouped revisions and lineage: %v", err)
	}
}
