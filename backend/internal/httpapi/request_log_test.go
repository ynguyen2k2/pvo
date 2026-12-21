package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRequestLogsExcludePrivateInput(t *testing.T) {
	var logs bytes.Buffer
	a := New(&rejectedLogin{err: errors.New("synthetic-private-database-diagnostic")}, contractOrigin)
	a.Logger = slog.New(slog.NewJSONHandler(&logs, nil))
	router := registered(a)

	for _, tc := range []struct {
		method, path, body, route string
		status                    int
	}{
		{"POST", "/api/v1/auth/login", "{\"username\":\"synthetic-private-user\",\"password\":\"synthetic-private-password\"}", "/api/v1/auth/login", 503},
		{"GET", "/api/v1/items/synthetic-private-id?text=synthetic-private-query", "", "/api/v1/items/{id}", 401},
		{"GET", "/api/v1/synthetic-private-unknown-path", "", "unmatched", 404},
	} {
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		req.Header.Set("Origin", contractOrigin)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-CSRF-Token", "synthetic-private-csrf")
		req.Header.Set("Authorization", "Bearer synthetic-private-credential")
		req.Header.Set("X-Request-ID", "synthetic-private-client-correlation")
		req.AddCookie(&http.Cookie{Name: CookieName, Value: "synthetic-private-cookie"})
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if strings.Contains(logs.String(), "synthetic-private-") {
			t.Fatal("request log included private request or store data")
		}
		var event map[string]any
		if err := json.Unmarshal(logs.Bytes(), &event); err != nil {
			t.Fatal("expected one structured request event")
		}
		duration, valid := event["duration_ms"].(float64)
		if event["request_id"] != w.Header().Get("X-Request-ID") || event["request_id"] == "" ||
			event["route"] != tc.route || event["status"] != float64(tc.status) ||
			w.Code != tc.status || !valid || duration < 0 {
			t.Fatalf("missing expected safe request fields for status %d", tc.status)
		}
		logs.Reset()
	}
}
