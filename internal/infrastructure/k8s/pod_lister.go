package k8s

import (
	"context"
	"fmt"
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"

	"github.com/mortezakarimi/k8s-mini-explorer/internal/domain"
	"github.com/mortezakarimi/k8s-mini-explorer/internal/domain/pod"
)

// PodLister is the Kubernetes adapter for pod.Lister.
type PodLister struct {
	client kubernetes.Interface
	now    func() time.Time
}

// NewPodLister creates a PodLister backed by the given clientset.
func NewPodLister(client kubernetes.Interface, now func() time.Time) *PodLister {
	return &PodLister{client: client, now: now}
}

// ListPods returns pods in the given namespace.
func (l *PodLister) ListPods(ctx context.Context, namespace string) ([]pod.Pod, error) {
	if l.client == nil {
		return nil, domain.ErrClusterUnavailable
	}

	if _, err := l.client.CoreV1().Namespaces().Get(ctx, namespace, metav1.GetOptions{}); err != nil {
		return nil, mapAPIError(err)
	}

	list, err := l.client.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, mapAPIError(err)
	}

	now := l.now()
	pods := make([]pod.Pod, 0, len(list.Items))
	for _, item := range list.Items {
		pods = append(pods, pod.Pod{
			Name:   item.Name,
			Status: string(item.Status.Phase),
			Age:    pod.FormatAge(item.CreationTimestamp.Time, now),
		})
	}
	return pods, nil
}

func mapAPIError(err error) error {
	if apierrors.IsNotFound(err) {
		return domain.ErrNamespaceNotFound
	}
	if apierrors.IsForbidden(err) {
		return domain.ErrForbidden
	}
	return fmt.Errorf("%w: %v", domain.ErrInternal, err)
}
