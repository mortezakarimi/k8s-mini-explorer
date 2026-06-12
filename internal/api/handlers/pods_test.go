package handlers_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"

	"github.com/mortezakarimi/k8s-mini-explorer/internal/api/models"
	"github.com/mortezakarimi/k8s-mini-explorer/internal/domain"
	domainpod "github.com/mortezakarimi/k8s-mini-explorer/internal/domain/pod"
	"github.com/mortezakarimi/k8s-mini-explorer/internal/infrastructure/k8s"
	podservice "github.com/mortezakarimi/k8s-mini-explorer/internal/service/pod"
)

func TestListPods_returnsPods(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 6, 12, 12, 0, 0, 0, time.UTC)
	ns := &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "sample-wordpress"}}
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:              "wordpress-abc",
			Namespace:         "sample-wordpress",
			CreationTimestamp: metav1.NewTime(now.Add(-90 * time.Minute)),
		},
		Status: corev1.PodStatus{Phase: corev1.PodRunning},
	}

	client := fake.NewClientset(ns, pod)
	lister := k8s.NewPodLister(client, func() time.Time { return now })
	svc := podservice.New(lister)
	router := setupRouter(t, svc, nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/namespaces/sample-wordpress/pods", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d body=%s", rec.Code, http.StatusOK, rec.Body.String())
	}

	var body []models.Pod
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(body) != 1 {
		t.Fatalf("len(pods) = %d, want 1", len(body))
	}
	if body[0].Name != "wordpress-abc" || body[0].Status != "Running" || body[0].Age != "1h" {
		t.Fatalf("pod = %+v, want name=wordpress-abc status=Running age=1h", body[0])
	}
}

func TestListPods_emptyNamespace(t *testing.T) {
	t.Parallel()

	router := setupRouter(t, podservice.New(k8s.NewPodLister(fake.NewClientset(), time.Now)), nil)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/namespaces/%20/pods", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	assertErrorCode(t, rec, "invalid_namespace")
}

func TestListPods_namespaceNotFound(t *testing.T) {
	t.Parallel()

	lister := k8s.NewPodLister(fake.NewClientset(), time.Now)
	router := setupRouter(t, podservice.New(lister), nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/namespaces/missing-ns/pods", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
	assertErrorCode(t, rec, "not_found")
}

type forbiddenLister struct{}

func (forbiddenLister) ListPods(_ context.Context, _ string) ([]domainpod.Pod, error) {
	return nil, domain.ErrForbidden
}

func TestListPods_forbidden(t *testing.T) {
	t.Parallel()

	router := setupRouter(t, forbiddenLister{}, nil)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/namespaces/sample-wordpress/pods", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusForbidden)
	}
	assertErrorCode(t, rec, "forbidden")
}

func TestListPods_clusterUnavailable(t *testing.T) {
	t.Parallel()

	router := setupRouter(t, podservice.New(nil), nil)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/namespaces/sample-wordpress/pods", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusServiceUnavailable)
	}
	assertErrorCode(t, rec, "cluster_unavailable")
}

func assertErrorCode(t *testing.T, rec *httptest.ResponseRecorder, code string) {
	t.Helper()
	var body models.ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if body.Code != code {
		t.Fatalf("code = %q, want %q", body.Code, code)
	}
}
