package handlers_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mortezakarimi/k8s-mini-explorer/internal/api/models"
)

func TestPing_returnsPong(t *testing.T) {
	t.Parallel()

	router := setupRouter(t, nil)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/ping", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var body models.PingResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if body.Message != "pong" {
		t.Fatalf("message = %q, want pong", body.Message)
	}
}
