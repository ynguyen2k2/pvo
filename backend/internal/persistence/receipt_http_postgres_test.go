package persistence

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"pvo.local/backend/internal/access"
	"pvo.local/backend/internal/credentials"
	"pvo.local/backend/internal/generated/api"
	"pvo.local/backend/internal/httpapi"
	"pvo.local/backend/internal/operations"
)

const receiptTestOrigin = "https://pvo-receipt-test.invalid"

type receiptHTTP struct {
	ctx    context.Context
	url    string
	client *http.Client
	csrf   string
}

func startReceiptHTTP(t *testing.T, ctx context.Context, config *pgxpool.Config, migrator *pgxpool.Pool) receiptHTTP {
	t.Helper()
	password := os.Getenv("PVO_TEST_RUNTIME_PASSWORD")
	if password == "" {
		t.Fatal("run with the disposable PostgreSQL runner")
	}
	runtime := config.Copy()
	runtime.ConnConfig.User = "pvo_check_runtime"
	runtime.ConnConfig.Password = password
	pool, err := pgxpool.NewWithConfig(ctx, runtime)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	hash, err := credentials.Hash("synthetic-receipt-test-password")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := migrator.Exec(ctx, "UPDATE pvo_ops.owner_account SET password_hash = $1 WHERE id = $2", hash, mutationOwner); err != nil {
		t.Fatal(err)
	}
	a := httpapi.New(access.Service{
		Store: AccessStore{Pool: pool}, Verify: credentials.Verify, DummyHash: hash, Key: make([]byte, 32),
	}, receiptTestOrigin)
	a.Receipts = ReceiptReader{Pool: pool}
	router := chi.NewRouter()
	a.Register(router)
	server := httptest.NewTLSServer(router)
	t.Cleanup(server.Close)
	client := server.Client()
	client.Jar, err = cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	h := receiptHTTP{ctx: ctx, url: server.URL, client: client}
	r, body := h.call(t, http.MethodPost, "/auth/login", receiptTestOrigin,
		`{"username":"synthetic-owner","password":"synthetic-receipt-test-password"}`)
	var session api.Session
	if err := json.Unmarshal(body, &session); err != nil || r.StatusCode != http.StatusOK || session.CsrfToken == "" {
		t.Fatalf("HTTPS login status %d, decode error %v", r.StatusCode, err)
	}
	h.csrf = session.CsrfToken
	return h
}

func (h receiptHTTP) check(t *testing.T, key, operationID string, expectedHeads ...operations.Head) {
	t.Helper()
	r, body := h.call(t, http.MethodGet, "/receipts/"+key, receiptTestOrigin, "")
	var receipt api.Receipt
	if err := json.Unmarshal(body, &receipt); err != nil || r.StatusCode != http.StatusOK || receipt.Key != key {
		t.Fatalf("receipt status %d, body %s, decode error %v", r.StatusCode, body, err)
	}
	if operationID == "" {
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(body, &fields); err != nil || len(fields) != 2 ||
			receipt.State != api.UnknownOrExpired || receipt.Outcome != nil {
			t.Fatalf("unknown receipt disclosed data or state: %s", body)
		}
		t.Log("GET receipt returned 200 unknown_or_expired with only the key and state.")
		return
	}
	if receipt.State != api.Committed || receipt.OperationId == nil || receipt.OperationId.String() != operationID ||
		receipt.Outcome == nil || receipt.Outcome.OperationId.String() != operationID ||
		receipt.ExpiresAt == nil || !receipt.ExpiresAt.After(receipt.Outcome.CommittedAt) ||
		!receipt.ExpiresAt.Equal(receipt.Outcome.CommittedAt.Add(7*24*time.Hour)) {
		t.Fatalf("incorrect committed receipt: %s", body)
	}
	if len(expectedHeads) == 0 {
		if len(receipt.Outcome.AffectedHeads) != 1 || receipt.Outcome.AffectedHeads[0].RevisionId.String() != operationID {
			t.Fatal("incorrect single-revision outcome")
		}
	} else {
		heads := make([]operations.Head, 0, len(receipt.Outcome.AffectedHeads))
		for _, head := range receipt.Outcome.AffectedHeads {
			heads = append(heads, operations.Head{SubjectID: head.SubjectId.String(), RevisionID: head.RevisionId.String()})
		}
		if err := operations.MatchExpectedHeads(expectedHeads, heads); err != nil {
			t.Fatal("incorrect grouped revision heads")
		}
	}
	t.Log("GET receipt returned 200 committed with the persisted outcome and expiry.")
}

func (h receiptHTTP) checkGuards(t *testing.T, key string) {
	t.Helper()
	for _, test := range []struct {
		method, path, origin string
		status               int
		code                 api.ErrorCode
	}{
		{http.MethodGet, "/receipts/bad-key", receiptTestOrigin, 400, api.INVALIDREQUEST},
		{http.MethodGet, "/receipts/" + key, "https://foreign-origin.invalid", 403, api.FORBIDDEN},
	} {
		r, body := h.call(t, test.method, test.path, test.origin, "")
		checkReceiptError(t, r, body, test.status, test.code)
	}
	// Exercise the complete gated route inventory over HTTPS with a real session.
	pathParams := strings.NewReplacer("{id}", mutationSubject, "{dimension}", "tone")
	checkPendingRoutes := func(t *testing.T, h receiptHTTP, status int, code api.ErrorCode) {
		for _, route := range httpapi.PendingRoutes {
			path := pathParams.Replace(strings.TrimPrefix(route.Path, "/api/v1"))
			res, body := h.call(t, route.Method, path, receiptTestOrigin, "")
			checkReceiptError(t, res, body, status, code)
		}
	}
	t.Run("authenticated_phase_gate", func(t *testing.T) {
		checkPendingRoutes(t, h, 503, api.PHASEUNAVAILABLE)
	})

	// Retain the original cookie in a different client so logout verifies server-side revocation.
	staleClient := *h.client
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	staleClient.Jar = jar
	r, _ := h.call(t, http.MethodGet, "/receipts/"+key, receiptTestOrigin, "")
	jar.SetCookies(r.Request.URL, h.client.Jar.Cookies(r.Request.URL))
	r, _ = h.call(t, http.MethodPost, "/auth/logout", receiptTestOrigin, "")
	if r.StatusCode != http.StatusNoContent {
		t.Fatalf("logout status %d", r.StatusCode)
	}
	r, body := h.call(t, http.MethodGet, "/receipts/"+key, receiptTestOrigin, "")
	checkReceiptError(t, r, body, 401, api.UNAUTHENTICATED)
	t.Run("signed_out_denied", func(t *testing.T) {
		checkPendingRoutes(t, h, 401, api.UNAUTHENTICATED)
	})
	h.client = &staleClient
	r, body = h.call(t, http.MethodGet, "/receipts/"+key, receiptTestOrigin, "")
	checkReceiptError(t, r, body, 401, api.UNAUTHENTICATED)
	t.Run("revoked_cookie_denied", func(t *testing.T) {
		checkPendingRoutes(t, h, 401, api.UNAUTHENTICATED)
	})
}

func checkReceiptError(t *testing.T, r *http.Response, body []byte, status int, code api.ErrorCode) {
	t.Helper()
	var response api.Error
	if err := json.Unmarshal(body, &response); err != nil || r.StatusCode != status ||
		response.Code != code || response.RequestId != r.Header.Get("X-Request-ID") {
		t.Fatalf("%s %s returned %d %s, want HTTP %d %s", r.Request.Method, r.Request.URL.Path, r.StatusCode, body, status, code)
	}
}

func (h receiptHTTP) call(t *testing.T, method, path, origin, payload string) (*http.Response, []byte) {
	t.Helper()
	req, err := http.NewRequestWithContext(h.ctx, method, h.url+"/api/v1"+path, strings.NewReader(payload))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Origin", origin)
	if h.csrf != "" && method != http.MethodGet {
		req.Header.Set("X-CSRF-Token", h.csrf)
	}
	if payload != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	r, err := h.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	body, err := io.ReadAll(r.Body)
	if err != nil {
		t.Fatal(err)
	}
	if r.Header.Get("Cache-Control") != "no-store" || r.Header.Get("X-Request-ID") == "" {
		t.Fatalf("response is missing no-store or request ID, status %d", r.StatusCode)
	}
	return r, body
}
