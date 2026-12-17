package persistence

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"pvo.local/backend/internal/access"
	"pvo.local/backend/internal/credentials"
)

func TestOwnerResetPostgres(t *testing.T) {
	dsn := os.Getenv("PVO_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("requires a fresh, migrated disposable PostgreSQL 18 database")
	}
	if os.Getenv("PVO_DISPOSABLE_DB") != "YES" {
		t.Fatal("explicit disposable database confirmation required")
	}
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil || config.ConnConfig.Host != "127.0.0.1" || len(config.ConnConfig.Fallbacks) != 0 {
		t.Fatal("requires a single IPv4 loopback PostgreSQL connection")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal("could not open disposable database pool")
	}
	defer pool.Close()

	const username = "synthetic-reset-owner"
	const oldPassword = "synthetic-old-owner-password"
	const newPassword = "synthetic-new-owner-password"
	oldHash, err := credentials.Hash(oldPassword)
	if err != nil {
		t.Fatal(err)
	}
	newHash, err := credentials.Hash(newPassword)
	if err != nil {
		t.Fatal(err)
	}
	ownerID := testUUID(t)
	if _, err := pool.Exec(ctx, `INSERT INTO pvo_ops.owner_account (id, username, password_hash)
		VALUES ($1::uuid, $2, $3)`, ownerID, username, oldHash); err != nil {
		t.Fatal("could not create synthetic owner in the empty disposable database")
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := pool.Exec(cleanup, `DELETE FROM pvo_ops.session WHERE owner_id = $1::uuid`, ownerID); err != nil {
			t.Error("could not clean up synthetic sessions")
		}
		if _, err := pool.Exec(cleanup, `DELETE FROM pvo_ops.owner_account WHERE id = $1::uuid`, ownerID); err != nil {
			t.Error("could not clean up synthetic owner")
		}
	}()

	service := access.Service{Store: AccessStore{Pool: pool}, Verify: credentials.Verify, DummyHash: oldHash, Key: make([]byte, 32)}
	_, previousToken, err := service.Login(ctx, username, oldPassword)
	if err != nil {
		t.Fatal("initial synthetic login failed")
	}
	if _, err := service.Current(ctx, previousToken); err != nil {
		t.Fatal("initial session is unavailable")
	}

	// Run the reset between password verification and session insertion.
	var resetErr error
	racing := service
	racing.Verify = func(hash, password string) bool {
		ok := credentials.Verify(hash, password)
		resetErr = ResetOwnerPassword(ctx, pool, username, newHash)
		return ok
	}
	if _, _, err := racing.Login(ctx, username, oldPassword); !errors.Is(err, access.ErrDenied) || resetErr != nil {
		t.Fatalf("reset failed or stale login was admitted: reset=%v, login=%v", resetErr, err)
	}
	if _, err := service.Current(ctx, previousToken); !errors.Is(err, access.ErrDenied) {
		t.Fatal("the old session remained usable")
	}
	if _, _, err := service.Login(ctx, username, oldPassword); !errors.Is(err, access.ErrDenied) {
		t.Fatal("the old password remained usable")
	}
	if _, _, err := service.Login(ctx, username, newPassword); err != nil {
		t.Fatal("the new password was rejected")
	}

	var version int64
	var revoked, active, staleActive int
	err = pool.QueryRow(ctx, `
		SELECT a.credential_version,
		       count(*) FILTER (WHERE s.revoked_at IS NOT NULL),
		       count(*) FILTER (WHERE s.revoked_at IS NULL),
		       count(*) FILTER (WHERE s.revoked_at IS NULL AND s.credential_version <> a.credential_version)
		FROM pvo_ops.owner_account a JOIN pvo_ops.session s ON s.owner_id = a.id
		WHERE a.id = $1::uuid GROUP BY a.credential_version`, ownerID).Scan(&version, &revoked, &active, &staleActive)
	if err != nil || version != 2 || revoked != 1 || active != 1 || staleActive != 0 {
		t.Fatalf("unexpected persisted reset state: version=%d revoked=%d active=%d stale=%d err=%v", version, revoked, active, staleActive, err)
	}
}
