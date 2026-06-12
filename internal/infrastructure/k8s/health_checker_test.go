package k8s_test

import (
	"context"
	"errors"
	"testing"

	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes/fake"
	"k8s.io/client-go/rest"
	k8stesting "k8s.io/client-go/testing"

	"github.com/mortezakarimi/k8s-mini-explorer/internal/domain"
	"github.com/mortezakarimi/k8s-mini-explorer/internal/domain/cluster"
	"github.com/mortezakarimi/k8s-mini-explorer/internal/infrastructure/k8s"
)

func TestHealthChecker_Check_healthy(t *testing.T) {
	t.Parallel()

	client := fake.NewClientset()
	checker := k8s.NewHealthChecker(client, &rest.Config{Host: "https://127.0.0.1:6443"}, "minikube")

	status, err := checker.Check(context.Background())
	if err != nil {
		t.Fatalf("Check() error = %v", err)
	}
	if status.Status != cluster.StatusHealthy {
		t.Fatalf("Status = %q, want %q", status.Status, cluster.StatusHealthy)
	}
	if status.Cluster.Host != "https://127.0.0.1:6443" {
		t.Fatalf("Host = %q, want https://127.0.0.1:6443", status.Cluster.Host)
	}
	if status.Cluster.Context != "minikube" {
		t.Fatalf("Context = %q, want minikube", status.Cluster.Context)
	}
	if status.Cluster.ServerVersion == "" {
		t.Fatal("ServerVersion is empty")
	}
}

func TestHealthChecker_Check_nilClient(t *testing.T) {
	t.Parallel()

	checker := k8s.NewHealthChecker(nil, &rest.Config{Host: "https://127.0.0.1:6443"}, "minikube")

	_, err := checker.Check(context.Background())
	if !domain.IsClusterUnavailable(err) {
		t.Fatalf("error = %v, want ErrClusterUnavailable", err)
	}
}

func TestHealthChecker_Check_nilConfig(t *testing.T) {
	t.Parallel()

	client := fake.NewClientset()
	checker := k8s.NewHealthChecker(client, nil, "minikube")

	_, err := checker.Check(context.Background())
	if !domain.IsClusterUnavailable(err) {
		t.Fatalf("error = %v, want ErrClusterUnavailable", err)
	}
}

func TestHealthChecker_Check_discoveryFailure(t *testing.T) {
	t.Parallel()

	client := fake.NewClientset()
	client.PrependReactor("get", "version", func(action k8stesting.Action) (bool, runtime.Object, error) {
		return true, nil, errors.New("discovery unavailable")
	})

	checker := k8s.NewHealthChecker(client, &rest.Config{Host: "https://127.0.0.1:6443"}, "minikube")

	_, err := checker.Check(context.Background())
	if !domain.IsClusterUnavailable(err) {
		t.Fatalf("error = %v, want ErrClusterUnavailable", err)
	}
}
