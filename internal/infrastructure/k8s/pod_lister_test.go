package k8s_test

import (
	"context"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/kubernetes/fake"
	k8stesting "k8s.io/client-go/testing"

	"github.com/mortezakarimi/k8s-mini-explorer/internal/domain"
	"github.com/mortezakarimi/k8s-mini-explorer/internal/infrastructure/k8s"
)

func TestPodLister_ListPods(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 6, 12, 12, 0, 0, 0, time.UTC)
	ns := &corev1.Namespace{
		ObjectMeta: metav1.ObjectMeta{Name: "sample-wordpress"},
	}
	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:              "wordpress-abc",
			Namespace:         "sample-wordpress",
			CreationTimestamp: metav1.NewTime(now.Add(-2 * time.Hour)),
		},
		Status: corev1.PodStatus{Phase: corev1.PodRunning},
	}

	client := fake.NewClientset(ns, pod)
	lister := k8s.NewPodLister(client, func() time.Time { return now })

	pods, err := lister.ListPods(context.Background(), "sample-wordpress")
	if err != nil {
		t.Fatalf("ListPods() error = %v", err)
	}
	if len(pods) != 1 {
		t.Fatalf("len(pods) = %d, want 1", len(pods))
	}
	if pods[0].Name != "wordpress-abc" {
		t.Fatalf("Name = %q, want wordpress-abc", pods[0].Name)
	}
	if pods[0].Status != "Running" {
		t.Fatalf("Status = %q, want Running", pods[0].Status)
	}
	if pods[0].Age != "2h" {
		t.Fatalf("Age = %q, want 2h", pods[0].Age)
	}
}

func TestPodLister_ListPods_namespaceNotFound(t *testing.T) {
	t.Parallel()

	client := fake.NewClientset()
	lister := k8s.NewPodLister(client, time.Now)

	_, err := lister.ListPods(context.Background(), "missing-ns")
	if !domain.IsNamespaceNotFound(err) {
		t.Fatalf("error = %v, want ErrNamespaceNotFound", err)
	}
}

func TestPodLister_ListPods_forbidden(t *testing.T) {
	t.Parallel()

	client := fake.NewClientset(&corev1.Namespace{
		ObjectMeta: metav1.ObjectMeta{Name: "sample-wordpress"},
	})
	client.PrependReactor("get", "namespaces", func(action k8stesting.Action) (bool, runtime.Object, error) {
		return true, nil, apierrors.NewForbidden(schema.GroupResource{Group: "", Resource: "namespaces"}, "sample-wordpress", nil)
	})

	lister := k8s.NewPodLister(client, time.Now)

	_, err := lister.ListPods(context.Background(), "sample-wordpress")
	if !domain.IsForbidden(err) {
		t.Fatalf("error = %v, want ErrForbidden", err)
	}
}

func TestPodLister_ListPods_listForbidden(t *testing.T) {
	t.Parallel()

	client := fake.NewClientset(&corev1.Namespace{
		ObjectMeta: metav1.ObjectMeta{Name: "sample-wordpress"},
	})
	client.PrependReactor("list", "pods", func(action k8stesting.Action) (bool, runtime.Object, error) {
		return true, nil, apierrors.NewForbidden(schema.GroupResource{Group: "", Resource: "pods"}, "sample-wordpress", nil)
	})

	lister := k8s.NewPodLister(client, time.Now)

	_, err := lister.ListPods(context.Background(), "sample-wordpress")
	if !domain.IsForbidden(err) {
		t.Fatalf("error = %v, want ErrForbidden", err)
	}
}
