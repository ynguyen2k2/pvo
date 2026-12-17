package persistence

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"pvo.local/backend/internal/operations"
)

func testUUID(t *testing.T) string {
	t.Helper()
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		t.Fatal(err)
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
}

// Requires a migrated, disposable PostgreSQL 18 database. All synthetic rows
// are inserted inside Write and deliberately rolled back, including the heads.
// This checks SQL/codec round-trip and rollback, not committed auth/receipt flow.
func TestFormHistoryPostgresRollback(t *testing.T) {
	url := os.Getenv("PVO_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("PVO_TEST_DATABASE_URL not set")
	}
	if os.Getenv("PVO_DISPOSABLE_DB") != "YES" {
		t.Fatal("explicit disposable database confirmation required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	var version int
	if err = pool.QueryRow(ctx, `SELECT current_setting('server_version_num')::integer`).Scan(&version); err != nil {
		t.Fatal(err)
	}
	if version < 180000 || version >= 190000 {
		t.Fatal("expected PostgreSQL 18", version)
	}
	item, form, rev1, rev2, cs1, cs2 := testUUID(t), testUUID(t), testUUID(t), testUUID(t), testUUID(t), testUUID(t)
	rollback := errors.New("intentional integration test rollback")
	err = Write(ctx, pool, func(tx pgx.Tx) error {
		exec := func(sql string, args ...any) error { _, e := tx.Exec(ctx, sql, args...); return e }
		if e := exec(`INSERT INTO pvo.identity(id,kind,disposition) VALUES($1::uuid,'item','live'),($2::uuid,'form','live')`, item, form); e != nil {
			return e
		}
		if e := exec(`INSERT INTO pvo.knowledge_node(id,own_state) VALUES($1::uuid,'active')`, item); e != nil {
			return e
		}
		if e := exec(`INSERT INTO pvo.knowledge_item(id,language_id,canonical_form_id) VALUES($1::uuid,(SELECT id FROM pvo.language WHERE code='en'),$2::uuid)`, item, form); e != nil {
			return e
		}
		if e := exec(`INSERT INTO pvo.item_type(item_id,type_id) VALUES($1::uuid,(SELECT id FROM pvo.knowledge_type WHERE code='sentence'))`, item); e != nil {
			return e
		}
		if e := exec(`INSERT INTO pvo.form(id,item_id,text) VALUES($1::uuid,$2::uuid,'Synthetic history fixture.')`, form, item); e != nil {
			return e
		}
		if e := exec(`INSERT INTO pvo.live_content_origin(container_id,component_key,origin_id) VALUES($1::uuid,'text',$1::uuid),($1::uuid,'text',$2::uuid)`, form, item); e != nil {
			return e
		}
		m := MutationTx{tx}
		at := time.Now().UTC().Truncate(time.Microsecond)
		p, e := m.RecordFormHistory(ctx, form, "", rev1, cs1, "test_form", at)
		if e != nil {
			return e
		}
		if p == nil {
			return errors.New("missing first revision")
		}
		p, e = m.RecordFormHistory(ctx, form, rev1, rev2, cs2, "test_form", at)
		if e != nil {
			return e
		}
		if p != nil {
			return errors.New("unchanged data created revision")
		}
		if e = exec(`UPDATE pvo.form SET text='Synthetic history fixture changed.' WHERE id=$1::uuid`, form); e != nil {
			return e
		}
		p, e = m.RecordFormHistory(ctx, form, rev1, rev2, cs2, "test_form", at.Add(time.Second))
		if e != nil {
			return e
		}
		if p == nil || p.PredecessorID != rev1 {
			return errors.New("missing predecessor")
		}
		if _, e = m.RecordFormHistory(ctx, form, rev1, testUUID(t), testUUID(t), "test_form", at); !errors.Is(e, operations.ErrConflict) {
			return fmt.Errorf("stale predecessor not rejected: %v", e)
		}
		// Validate the actual stored state, not just returned plan.
		var n int
		if e = tx.QueryRow(ctx, `SELECT count(*) FROM pvo.revision_component_origin WHERE revision_id IN ($1::uuid,$2::uuid)`, rev1, rev2).Scan(&n); e != nil {
			return e
		}
		if n != 6 {
			return fmt.Errorf("unexpected origin count: %d", n)
		}
		var head string
		if e = tx.QueryRow(ctx, `SELECT revision_id::text FROM pvo.revision_head WHERE subject_id=$1::uuid`, form).Scan(&head); e != nil {
			return e
		}
		if head != rev2 {
			return errors.New("wrong revision head")
		}
		if e = exec(`SET CONSTRAINTS ALL IMMEDIATE`); e != nil {
			return e
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatalf("history round-trip: %v", err)
	}
	var n int
	if err = pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM pvo.identity WHERE id IN ($1::uuid,$2::uuid))+(SELECT count(*) FROM pvo.revision WHERE id IN ($3::uuid,$4::uuid))+(SELECT count(*) FROM pvo.change_set WHERE id IN ($5::uuid,$6::uuid))`, item, form, rev1, rev2, cs1, cs2).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatal("rollback left synthetic rows", n)
	}
}
