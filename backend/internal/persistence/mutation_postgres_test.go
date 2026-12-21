package persistence

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"pvo.local/backend/internal/access"
	"pvo.local/backend/internal/history"
	"pvo.local/backend/internal/operations"
)

const (
	mutationOwner   = "20000000-0000-4000-8000-000000000030"
	mutationSubject = "20000000-0000-4000-8000-000000000003"
	markerHead      = "20000000-0000-4000-8000-000000000203"
	originalHead    = "20000000-0000-4000-8000-000000000204"
	firstHead       = "20000000-0000-4000-8000-000000000301"
	finalHead       = "20000000-0000-4000-8000-000000000302"
	ackLostHead     = "20000000-0000-4000-8000-000000000303"
	fixtureKind     = "synthetic_mutation"
)

func TestMutationPostgres(t *testing.T) {
	dsn := os.Getenv("PVO_TEST_MUTATION_DATABASE")
	if dsn == "" {
		t.Skip("requires the disposable PostgreSQL runner with -MutationIntegration")
	}
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal("invalid disposable database configuration")
	}
	if config.ConnConfig.Host != "127.0.0.1" || config.ConnConfig.Database != "pvo_check_db" ||
		config.ConnConfig.User != "pvo_check_migrator" || len(config.ConnConfig.Fallbacks) != 0 {
		t.Fatal("requires the local disposable database and migration role")
	}
	config.ConnConfig.RuntimeParams["application_name"] = "pvo_mutation_integration"
	config.MaxConns = 3
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	defer pool.Close()
	defer cancel()

	_, err = pool.Exec(ctx, `
		UPDATE pvo_ops.owner_account SET enabled = true WHERE username = 'synthetic-owner';
		UPDATE pvo_ops.session SET issued_at = transaction_timestamp() - interval '1 minute',
			last_seen_at = transaction_timestamp(), expires_at = transaction_timestamp() + interval '1 hour';
		INSERT INTO pvo_ops.session (token_hash, owner_id, credential_version, csrf_hash, issued_at, expires_at, last_seen_at)
		SELECT decode(repeat('44', 32), 'hex'), id, credential_version, decode(repeat('55', 32), 'hex'),
			transaction_timestamp(), transaction_timestamp() + interval '1 hour', transaction_timestamp()
		FROM pvo_ops.owner_account WHERE username = 'synthetic-owner'`)
	if err != nil {
		t.Fatal(err)
	}
	var dbNow time.Time
	if err := pool.QueryRow(ctx, "SELECT clock_timestamp()").Scan(&dbNow); err != nil {
		t.Fatal(err)
	}
	var sessionA, sessionB [32]byte
	t.Run("seeded_classification_history", func(t *testing.T) {
		checkSeededClassificationHistory(t, ctx, pool)
	})

	t.Run("relationship_and_source_history", func(t *testing.T) {
		checkRelationshipAndSourceHistory(t, ctx, pool)
	})

	t.Run("aggregate_history_snapshots", func(t *testing.T) {
		checkAggregateHistorySnapshots(t, ctx, pool)
	})
	if err := Write(ctx, pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "INSERT INTO pvo.live_content_origin SELECT id, 'definition', id FROM pvo.meaning WHERE id = $1 UNION ALL SELECT id, 'definition', item_id FROM pvo.meaning WHERE id = $1", mutationSubject); err != nil {
			return err
		}
		components, err := (MutationTx{tx}).MeaningHistoryComponents(ctx, mutationSubject)
		if err != nil {
			return err
		}
		return appendRevision(ctx, tx, "synthetic_mutation_bootstrap", history.Revision{
			ID: originalHead, SubjectID: mutationSubject, PredecessorID: markerHead,
			ChangeSetID: originalHead, RecordedAt: dbNow, Components: components,
		})
	}); err != nil {
		t.Fatalf("initialize typed mutation fixture: %v", err)
	}

	for i := range sessionA {
		sessionA[i], sessionB[i] = 0x11, 0x44
	}
	request := func(sequence int, hash [32]byte, head, definition string) operations.Request {
		return operations.Request{
			OwnerID: mutationOwner, SessionHash: hash, Kind: fixtureKind,
			Key:    fmt.Sprintf("%s_%032x", dbNow.UTC().Format(operations.KeyLayout), sequence),
			Method: "PATCH", Path: "/fixture/meaning",
			Canonical: []byte(head + "\n" + definition),
			Expected:  []operations.Head{{SubjectID: mutationSubject, RevisionID: head}},
		}
	}
	runner := MutationRunner{Pool: pool}
	key := sha256.Sum256([]byte("synthetic postgres mutation integration verifier"))
	service := operations.Service{Runner: runner, Key: key[:]}
	first := request(1, sessionA, originalHead, "Synthetic winning definition.")
	second := request(2, sessionB, originalHead, "Synthetic competing definition.")
	winner := mutationFixtureWork(originalHead, firstHead, "Synthetic winning definition.")
	apply := winner.Apply
	entered, release := make(chan struct{}), make(chan struct{})
	winner.Apply = func(ctx context.Context, tx operations.Tx, now time.Time) (operations.Outcome, error) {
		close(entered)
		select {
		case <-release:
			return apply(ctx, tx, now)
		case <-ctx.Done():
			return operations.Outcome{}, ctx.Err()
		}
	}
	defer func() {
		select {
		case <-release:
		default:
			close(release)
		}
	}()
	type result struct {
		out operations.Outcome
		err error
	}
	won := make(chan result, 1)
	go func() {
		out, err := service.Execute(ctx, first, winner)
		won <- result{out, err}
	}()
	select {
	case <-entered:
	case got := <-won:
		t.Fatalf("first writer ended before applying: %v", got.err)
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	unexpectedApply := mutationFixtureWork(originalHead, finalHead, "Unexpected competing write.")
	unexpectedApply.Apply = func(context.Context, operations.Tx, time.Time) (operations.Outcome, error) {
		return operations.Outcome{}, errors.New("request unexpectedly reached Apply")
	}
	lost := make(chan error, 1)
	go func() {
		_, err := service.Execute(ctx, second, unexpectedApply)
		lost <- err
	}()
	waitForMutationLock(t, ctx, pool)
	close(release)
	committed := <-won
	if committed.err != nil {
		t.Fatal(committed.err)
	}
	if err := <-lost; !errors.Is(err, operations.ErrConflict) {
		t.Fatalf("competing request error = %v, want stale-head conflict", err)
	}
	assertMutationFixture(t, ctx, pool, firstHead, originalHead, "Synthetic winning definition.", 1)

	replayed, err := service.Execute(ctx, first, unexpectedApply)
	if err != nil || !reflect.DeepEqual(replayed, committed.out) {
		t.Fatalf("replayed outcome = %+v, %v; want %+v", replayed, err, committed.out)
	}
	mismatch := request(1, sessionB, originalHead, "Synthetic different request.")
	if _, err := service.Execute(ctx, mismatch, unexpectedApply); !errors.Is(err, operations.ErrMismatch) {
		t.Fatalf("same key, different request error = %v", err)
	}
	t.Log("Observed two PostgreSQL sessions contend for the lock, then verified stale rejection and receipt replay.")

	rejected := request(3, sessionB, firstHead, "Synthetic rolled-back definition.")
	invalid := mutationFixtureWork(firstHead, finalHead, "Synthetic rolled-back definition.")
	// Inject a dangling head after recording typed history. Its deferred foreign
	// key fails after receipt insertion, so rollback must undo both writes.
	dangling := testUUID(t)
	invalid.ValidateFinal = func(ctx context.Context, tx operations.Tx) error {
		_, err := tx.(MutationTx).tx.Exec(ctx, "UPDATE pvo.revision_head SET revision_id = $1 WHERE subject_id = $2", dangling, mutationSubject)
		return err
	}
	out, err := service.Execute(ctx, rejected, invalid)
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23503" || out.OperationID != "" {
		t.Fatalf("deferred constraint outcome = %+v, %v", out, err)
	}
	assertMutationFixture(t, ctx, pool, firstHead, originalHead, "Synthetic winning definition.", 1)
	t.Log("A deferred foreign key failure after receipt insertion rolled back the live row, revision, head and receipt.")

	httpReceipts := startReceiptHTTP(t, ctx, config, pool)
	valid := mutationFixtureWork(firstHead, finalHead, "Synthetic rolled-back definition.")
	if !t.Run("disconnect_before_commit", func(t *testing.T) {
		executeWithBrokenCommitSocket(t, ctx, config, service, rejected, valid, false)
		// Wait for the disconnected backend to release its transaction lock before
		// inspecting the result from an independent connection.
		if _, err := pool.Exec(ctx, "SELECT pg_advisory_xact_lock(70421,1)"); err != nil {
			t.Fatal(err)
		}
		assertMutationFixture(t, ctx, pool, firstHead, originalHead, "Synthetic winning definition.", 1)
		httpReceipts.check(t, rejected.Key, "")
		assertMutationFixture(t, ctx, pool, firstHead, originalHead, "Synthetic winning definition.", 1)
		out, err := service.Execute(ctx, rejected, valid)
		if err != nil || out.OperationID != finalHead {
			t.Fatalf("retry outcome = %+v, %v", out, err)
		}
		assertMutationFixture(t, ctx, pool, finalHead, firstHead, "Synthetic rolled-back definition.", 2)
		t.Log("Before COMMIT the socket closed. No write or receipt survived; the same-key retry applied once.")
	}) {
		t.FailNow()
	}

	const ackLostDefinition = "Synthetic committed definition with lost reply."
	ackLost := request(4, sessionB, finalHead, ackLostDefinition)
	t.Run("disconnect_after_commit", func(t *testing.T) {
		executeWithBrokenCommitSocket(t, ctx, config, service, ackLost,
			mutationFixtureWork(finalHead, ackLostHead, ackLostDefinition), true)
		assertMutationFixture(t, ctx, pool, ackLostHead, finalHead, ackLostDefinition, 3)
		httpReceipts.check(t, ackLost.Key, ackLostHead)
		out, err := service.Execute(ctx, ackLost, unexpectedApply)
		if err != nil || out.OperationID != ackLostHead {
			t.Fatalf("receipt replay outcome = %+v, %v", out, err)
		}
		assertMutationFixture(t, ctx, pool, ackLostHead, finalHead, ackLostDefinition, 3)
		t.Log("PostgreSQL confirmed COMMIT before the socket closed. The same-key retry replayed the receipt without applying again.")
	})

	t.Run("canonical_item_creation", func(t *testing.T) {
		checkCanonicalItemCreation(t, ctx, pool, service, dbNow, sessionA, sessionB, httpReceipts)
	})

	if _, err := pool.Exec(ctx, `
		UPDATE pvo_ops.operation_receipt SET blocked = true, request_verifier = NULL, outcome = NULL
		WHERE owner_id = $1 AND idempotency_key = $2`, mutationOwner, first.Key); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Execute(ctx, first, unexpectedApply); !errors.Is(err, operations.ErrUnavailable) {
		t.Fatalf("blocked receipt error = %v", err)
	}
	if _, err := pool.Exec(ctx, "UPDATE pvo_ops.session SET revoked_at = clock_timestamp() WHERE token_hash = $1", sessionB[:]); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Execute(ctx, rejected, unexpectedApply); !errors.Is(err, access.ErrDenied) {
		t.Fatalf("revoked session replay error = %v", err)
	}
	t.Log("Blocked receipt replay and revoked session replay were denied.")

	expired := request(5, sessionA, finalHead, ackLostDefinition)
	priorEpoch := request(6, sessionA, finalHead, ackLostDefinition)
	if _, err := pool.Exec(ctx, `
		INSERT INTO pvo_ops.operation_receipt (owner_id, idempotency_key, restore_epoch, operation_kind,
			request_verifier, outcome, committed_at, expires_at)
		SELECT r.owner_id, v.key, r.restore_epoch - v.epoch_delta, 'synthetic_receipt_read',
			r.request_verifier, r.outcome, r.committed_at - v.age, r.expires_at - v.age
		FROM pvo_ops.operation_receipt r CROSS JOIN (VALUES
			($3::text, interval '0 days', interval '8 days'),
			($4::text, interval '1 day', interval '0 days')
		) AS v(key, epoch_delta, age)
		WHERE r.owner_id = $1 AND r.idempotency_key = $2`,
		mutationOwner, ackLost.Key, expired.Key, priorEpoch.Key); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{first.Key, expired.Key, priorEpoch.Key} {
		httpReceipts.check(t, key, "")
	}
	assertMutationFixture(t, ctx, pool, ackLostHead, finalHead, ackLostDefinition, 3)

	t.Run("alternate_form_revision", func(t *testing.T) {
		checkAlternateFormEdit(t, ctx, pool, runner, key[:], dbNow, sessionA, httpReceipts)
	})
	t.Run("session_expires_during_write", func(t *testing.T) {
		const definition = "Synthetic definition after renewed authorization."
		for i, deadlineKind := range []string{"absolute", "idle"} {
			t.Run(deadlineKind, func(t *testing.T) {
				hash := sha256.Sum256([]byte("synthetic expiring session " + deadlineKind))
				var deadline time.Time
				err := pool.QueryRow(ctx, `
					WITH timing AS (SELECT clock_timestamp() AS start_at)
					INSERT INTO pvo_ops.session (token_hash, owner_id, credential_version,
					                             csrf_hash, issued_at, expires_at, last_seen_at)
					SELECT $1, a.id, a.credential_version, $1, start_at - interval '2 days',
					       CASE WHEN $3 = 'absolute' THEN start_at + interval '3 seconds'
					            ELSE start_at + interval '1 day' END,
					       CASE WHEN $3 = 'idle' THEN start_at - interval '24 hours' + interval '3 seconds'
					            ELSE start_at END
					FROM timing, pvo_ops.owner_account a WHERE a.id = $2
					RETURNING LEAST(expires_at, last_seen_at + interval '24 hours')`,
					hash[:], mutationOwner, deadlineKind).Scan(&deadline)
				if err != nil {
					t.Fatalf("create disposable expiring session: %v", err)
				}

				next := testUUID(t)
				req := request(60+i, hash, ackLostHead, definition)
				w := mutationFixtureWork(ackLostHead, next, definition)
				reachedFinal := false
				w.ValidateFinal = func(ctx context.Context, tx operations.Tx) error {
					db := tx.(MutationTx).tx
					var eligible bool
					if err := db.QueryRow(ctx, `
						SELECT clock_timestamp() < $1::timestamptz AND EXISTS (
							SELECT 1 FROM pvo.revision_head WHERE subject_id = $2 AND revision_id = $3
						)`, deadline, mutationSubject, next).Scan(&eligible); err != nil {
						return err
					}
					if !eligible {
						return errors.New("fixture must stage its typed head while the session is still valid")
					}
					reachedFinal = true
					_, err := db.Exec(ctx, "SELECT pg_sleep_until($1::timestamptz)", deadline)
					return err
				}
				out, err := service.Execute(ctx, req, w)
				if !reachedFinal || !errors.Is(err, access.ErrDenied) || out.OperationID != "" {
					t.Fatalf("session expired before commit without the expected rejection: %v", err)
				}
				assertMutationFixture(t, ctx, pool, ackLostHead, finalHead, ackLostDefinition, 3)
				httpReceipts.check(t, req.Key, "")

				if deadlineKind == "idle" {
					req.SessionHash = sessionA
					out, err := service.Execute(ctx, req, mutationFixtureWork(ackLostHead, next, definition))
					if err != nil || out.OperationID != next {
						t.Fatalf("same-key retry after renewed authorization: %v", err)
					}
					assertMutationFixture(t, ctx, pool, next, ackLostHead, definition, 4)
					httpReceipts.check(t, req.Key, next)
				}
				t.Log("The session expired after the typed revision was staged. Live data, history and receipt rolled back together.")
			})
		}
	})

	// The guard suite signs out the HTTPS client, so run it after the receipt checks.
	httpReceipts.checkGuards(t, ackLost.Key)
	t.Log("HTTPS verified blocked, expired and prior-epoch receipts, request and session checks, and the domain write gates.")
}

func mutationFixtureWork(previous, next, definition string) operations.Work {
	return operations.Work{
		RequiredHeads: func(context.Context, operations.Tx) ([]operations.Head, error) {
			return []operations.Head{{SubjectID: mutationSubject, RevisionID: previous}}, nil
		},
		Apply: func(ctx context.Context, tx operations.Tx, now time.Time) (operations.Outcome, error) {
			m := tx.(MutationTx)
			affected, err := m.recordAggregateRevisions(ctx, []aggregateRevisionTarget{{
				Kind: "meaning", SubjectID: mutationSubject, PredecessorID: previous, RevisionID: next,
			}}, next, fixtureKind, now, func() error {
				_, err := m.tx.Exec(ctx, "UPDATE pvo.meaning SET definition = $1 WHERE id = $2", definition, mutationSubject)
				return err
			})
			if err != nil {
				return operations.Outcome{}, err
			}
			return operations.Outcome{
				OperationID: next, ChangeSetID: next,
				AffectedHeads: affected,
				CreatedIDs:    []string{},
				UpdatedIDs:    []string{mutationSubject},
				RetiredIDs:    []string{},
				RemovedIDs:    []string{},
			}, nil
		},
		ValidateFinal: func(context.Context, operations.Tx) error { return nil },
	}
}

func assertMutationFixture(t *testing.T, ctx context.Context, pool *pgxpool.Pool, head, predecessor, definition string, count int) {
	t.Helper()
	var actualHead, actualPredecessor, actualDefinition string
	var receipts, changes, revisions int
	var typed bool
	if err := pool.QueryRow(ctx, `
		SELECT h.revision_id::text, r.predecessor_id::text, m.definition,
			(SELECT count(*) FROM pvo_ops.operation_receipt WHERE operation_kind = $2),
			(SELECT count(*) FROM pvo.change_set WHERE operation_kind = $2),
			(SELECT count(*) FROM pvo.revision WHERE subject_id = $1),
			r.retention = 'complete' AND c.component_kind = 'meaning.definition.v1' AND c.component_state = 'retained'
				AND c.retained_value = jsonb_build_object('version', 1, 'text', m.definition)
				AND (SELECT array_agg(o.origin_id ORDER BY o.origin_id) FROM pvo.revision_component_origin o
					WHERE o.revision_id = r.id AND o.component_key = 'definition') = ARRAY[m.item_id,m.id]
		FROM pvo.meaning m JOIN pvo.revision_head h ON h.subject_id = m.id
		JOIN pvo.revision r ON r.id = h.revision_id
		JOIN pvo.revision_component c ON c.revision_id = r.id AND c.component_key = 'definition'
		WHERE m.id = $1`,
		mutationSubject, fixtureKind).Scan(&actualHead, &actualPredecessor, &actualDefinition, &receipts, &changes, &revisions, &typed); err != nil {
		t.Fatal(err)
	}
	if actualHead != head || actualPredecessor != predecessor || actualDefinition != definition ||
		!typed || receipts != count || changes != count || revisions != count+3 {
		t.Fatalf("fixture state: head %s predecessor %s definition %q receipts %d change sets %d revisions %d typed definition and origins %t",
			actualHead, actualPredecessor, actualDefinition, receipts, changes, revisions, typed)
	}
}

func waitForMutationLock(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		var waiting bool
		if err := pool.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM pg_locks l JOIN pg_stat_activity a USING (pid)
				WHERE a.application_name = 'pvo_mutation_integration' AND l.locktype = 'advisory'
				AND l.classid = 70421 AND l.objid = 1 AND NOT l.granted
			)`).Scan(&waiting); err != nil {
			t.Fatalf("observe waiting writer: %v", err)
		}
		if waiting {
			return
		}
		select {
		case <-ctx.Done():
			t.Fatalf("second writer never waited for the transaction lock: %v", ctx.Err())
		case <-ticker.C:
		}
	}
}
