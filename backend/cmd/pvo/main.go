package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"pvo.local/backend/internal/access"
	"pvo.local/backend/internal/credentials"
	"pvo.local/backend/internal/httpapi"
	"pvo.local/backend/internal/persistence"
)

func main() {
	if err := run(); err != nil {
		slog.Error("startup or operator command failed", "category", err.Error())
		os.Exit(1)
	}
}
func run() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cfg, err := pgxpool.ParseConfig(os.Getenv("PVO_DATABASE_URL"))
	if err != nil || os.Getenv("PVO_DATABASE_URL") == "" {
		return errors.New("database configuration missing or invalid")
	}
	cfg.MaxConns = 3
	cfg.MinConns = 0
	cfg.MaxConnIdleTime = 5 * time.Minute
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return errors.New("database pool initialization failed")
	}
	defer pool.Close()
	if err = pool.Ping(ctx); err != nil {
		return errors.New("database unavailable")
	}
	var ready bool
	// Check migration metadata without requiring an operator login to read domain data or the restore epoch.
	err = pool.QueryRow(ctx, `
		SELECT NOT EXISTS (
			SELECT 1 FROM (VALUES
				('pvo', 'knowledge_item'),
				('pvo_ops', 'owner_account'),
				('pvo_ops', 'operation_receipt')
			) AS required(schema_name, table_name)
			WHERE NOT EXISTS (
				SELECT 1 FROM pg_catalog.pg_class c
				JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
				WHERE n.nspname = required.schema_name AND c.relname = required.table_name
				  AND c.relkind IN ('r', 'p')
			)
		) AND EXISTS (
			SELECT 1 FROM pg_catalog.pg_attribute a
			JOIN pg_catalog.pg_class c ON c.oid = a.attrelid
			JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
			WHERE n.nspname = 'pvo_ops' AND c.relname = 'owner_account'
			  AND a.attname = 'restore_epoch' AND a.attnum > 0 AND NOT a.attisdropped
		)`).Scan(&ready)
	if err != nil || !ready {
		return errors.New("apply reviewed migrations first")
	}
	if len(os.Args) > 1 {
		if len(os.Args) == 3 && os.Args[1] == "init-owner" {
			return provision(ctx, pool, os.Args[2])
		}
		if len(os.Args) == 4 && os.Args[1] == "owner" && os.Args[2] == "reset" {
			return resetOwner(ctx, pool, os.Args[3])
		}
		return errors.New("unknown command")
	}
	// Local development only: full M0 acceptance, DB role and TLS gates pending.
	if os.Getenv("PVO_DEV_ONLY") != "1" {
		return errors.New("this foundation build is development-only; set PVO_DEV_ONLY=1")
	}
	origin := os.Getenv("PVO_ORIGIN")
	u, e := url.Parse(origin)
	if e != nil || !httpapi.ValidOrigin(origin) || u.Host == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
		return errors.New("invalid trusted origin")
	}
	key, e := base64.StdEncoding.Strict().DecodeString(os.Getenv("PVO_CSRF_KEY"))
	if e != nil || len(key) != 32 {
		return errors.New("PVO_CSRF_KEY must be 32 random bytes encoded as base64")
	}
	dummy, e := credentials.Hash("dummy-password-not-an-account")
	if e != nil {
		return errors.New("credential initialization failed")
	}
	a := httpapi.New(access.Service{Store: persistence.AccessStore{Pool: pool}, Verify: credentials.Verify, DummyHash: dummy, Key: key}, origin)
	a.Logger = slog.New(slog.NewJSONHandler(os.Stderr, nil))
	a.Receipts = persistence.ReceiptReader{Pool: pool}
	r := chi.NewRouter()
	a.Register(r)
	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) })
	r.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		if pool.Ping(r.Context()) != nil {
			w.WriteHeader(503)
			return
		}
		w.WriteHeader(204)
	})
	addr := os.Getenv("PVO_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	host, _, e := net.SplitHostPort(addr)
	if e != nil || net.ParseIP(host) == nil || !net.ParseIP(host).IsLoopback() {
		return errors.New("development server must bind loopback")
	}
	srv := &http.Server{Addr: addr, Handler: r, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 12 * time.Second, WriteTimeout: 12 * time.Second, IdleTimeout: 45 * time.Second, MaxHeaderBytes: 16384}
	stop, done := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer done()
	ch := make(chan error, 1)
	go func() { ch <- srv.ListenAndServe() }()
	slog.Info("PVO development API listening", "address", addr)
	select {
	case e := <-ch:
		if !errors.Is(e, http.ErrServerClosed) {
			return errors.New("HTTP listener failed")
		}
		return nil
	case <-stop.Done():
		shutdown, c := context.WithTimeout(context.Background(), 10*time.Second)
		defer c()
		return srv.Shutdown(shutdown)
	}
}
func ownerPasswordHash(user string) (string, error) {
	if strings.TrimSpace(user) != user || user == "" || len([]rune(user)) > 128 {
		return "", errors.New("invalid username")
	}
	// Password via standard input only. No arguments, environment, or logs.
	raw, err := io.ReadAll(io.LimitReader(bufio.NewReader(os.Stdin), 4099))
	if err != nil || len(raw) > 4098 {
		return "", errors.New("invalid password input")
	}
	password := strings.TrimSuffix(strings.TrimSuffix(string(raw), "\n"), "\r")
	// An operator must provision a password the JSON login endpoint can accept.
	if !utf8.ValidString(password) || utf8.RuneCountInString(password) > 1024 {
		return "", errors.New("password must be valid UTF-8 and at most 1024 characters")
	}
	return credentials.Hash(password)
}

func resetOwner(ctx context.Context, pool *pgxpool.Pool, user string) error {
	hash, err := ownerPasswordHash(user)
	if err != nil {
		return err
	}
	if err = persistence.ResetOwnerPassword(ctx, pool, user, hash); err != nil {
		if errors.Is(err, persistence.ErrCommitUnknown) {
			return errors.New("owner password reset outcome unknown; verify locally before retrying")
		}
		return errors.New("owner password reset failed")
	}
	fmt.Println("Owner password reset and existing sessions revoked.")
	return nil
}

func provision(ctx context.Context, pool *pgxpool.Pool, user string) error {
	hash, e := ownerPasswordHash(user)
	if e != nil {
		return e
	}
	b := make([]byte, 16)
	if _, e = rand.Read(b); e != nil {
		return errors.New("random generation failed")
	}
	b[6] = (b[6] & 15) | 64
	b[8] = (b[8] & 63) | 128
	id := fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
	e = persistence.Write(ctx, pool, func(tx pgx.Tx) error {
		_, e := tx.Exec(ctx, `INSERT INTO pvo_ops.owner_account(id,username,password_hash) VALUES ($1::uuid,$2,$3)`, id, user, hash)
		return e
	})
	if e != nil {
		return errors.New("owner creation failed or outcome unknown; inspect local database before retry")
	}
	fmt.Println("Owner created. No password or session token printed.")
	return nil
}
