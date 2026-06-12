package handlers_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mortezakarimi/k8s-mini-explorer/internal/api/models"
	"github.com/mortezakarimi/k8s-mini-explorer/internal/domain"
	"github.com/mortezakarimi/k8s-mini-explorer/internal/domain/cluster"
)

type stubHealthChecker struct {
	status cluster.HealthStatus
	err    error
}

func (s stubHealthChecker) Check(_ context.Context) (cluster.HealthStatus, error) {
	return s.status, s.err
}

func TestHealth_returnsClusterInfo(t *testing.T) {
	t.Parallel()

	checker := stubHealthChecker{
		status: cluster.HealthStatus{
			Status: cluster.StatusHealthy,
			Cluster: cluster.ClusterInfo{
				Host:          "https://127.0.0.1:6443",
				Context:       "minikube",
				ServerVersion: "v1.30.0",
			},
		},
	}
	router := setupRouter(t, nil, checker)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d body=%s", rec.Code, http.StatusOK, rec.Body.String())
	}

	var body models.HealthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if body.Status != "healthy" {
		t.Fatalf("status = %q, want healthy", body.Status)
	}
	if body.Cluster.Host != "https://127.0.0.1:6443" {
		t.Fatalf("host = %q, want https://127.0.0.1:6443", body.Cluster.Host)
	}
	if body.Cluster.Context != "minikube" {
		t.Fatalf("context = %q, want minikube", body.Cluster.Context)
	}
	if body.Cluster.ServerVersion != "v1.30.0" {
		t.Fatalf("serverVersion = %q, want v1.30.0", body.Cluster.ServerVersion)
	}
}

func TestHealth_clusterUnavailable(t *testing.T) {
	t.Parallel()

	router := setupRouter(t, nil, stubHealthChecker{err: domain.ErrClusterUnavailable})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusServiceUnavailable)
	}

	var body models.ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if body.Code != "cluster_unavailable" {
		t.Fatalf("code = %q, want cluster_unavailable", body.Code)
	}
}

func TestHealth_nilChecker(t *testing.T) {
	t.Parallel()

	router := setupRouter(t, nil, nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusServiceUnavailable)
	}
}
