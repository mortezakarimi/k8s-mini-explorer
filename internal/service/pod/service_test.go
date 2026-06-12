package pod_test

import (
	"context"
	"errors"
	"testing"

	"github.com/mortezakarimi/k8s-mini-explorer/internal/domain"
	domainpod "github.com/mortezakarimi/k8s-mini-explorer/internal/domain/pod"
	podservice "github.com/mortezakarimi/k8s-mini-explorer/internal/service/pod"
)

type stubLister struct {
	pods []domainpod.Pod
	err  error
}

func (s stubLister) ListPods(_ context.Context, _ string) ([]domainpod.Pod, error) {
	return s.pods, s.err
}

func TestService_ListPods_invalidNamespace(t *testing.T) {
	t.Parallel()

	svc := podservice.New(stubLister{})
	_, err := svc.ListPods(context.Background(), "")
	if !domain.IsInvalidNamespace(err) {
		t.Fatalf("error = %v, want ErrInvalidNamespace", err)
	}
}

func TestService_ListPods_delegatesToLister(t *testing.T) {
	t.Parallel()

	want := []domainpod.Pod{{Name: "pod-a", Status: "Running", Age: "1h"}}
	svc := podservice.New(stubLister{pods: want})

	pods, err := svc.ListPods(context.Background(), "sample-wordpress")
	if err != nil {
		t.Fatalf("ListPods() error = %v", err)
	}
	if len(pods) != 1 || pods[0].Name != "pod-a" {
		t.Fatalf("pods = %+v, want %+v", pods, want)
	}
}

func TestService_ListPods_propagatesListerError(t *testing.T) {
	t.Parallel()

	svc := podservice.New(stubLister{err: domain.ErrNamespaceNotFound})
	_, err := svc.ListPods(context.Background(), "missing")
	if !errors.Is(err, domain.ErrNamespaceNotFound) {
		t.Fatalf("error = %v, want ErrNamespaceNotFound", err)
	}
}
