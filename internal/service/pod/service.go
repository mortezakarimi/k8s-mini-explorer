package pod

import (
	"context"
	"strings"

	"github.com/mortezakarimi/k8s-mini-explorer/internal/domain"
	"github.com/mortezakarimi/k8s-mini-explorer/internal/domain/pod"
)

// Service orchestrates pod listing with input validation.
type Service struct {
	lister pod.Lister
}

// New creates a Pod service backed by the given lister port.
func New(lister pod.Lister) *Service {
	return &Service{lister: lister}
}

// ListPods returns pods in the given namespace.
func (s *Service) ListPods(ctx context.Context, namespace string) ([]pod.Pod, error) {
	if strings.TrimSpace(namespace) == "" {
		return nil, domain.ErrInvalidNamespace
	}
	if s.lister == nil {
		return nil, domain.ErrClusterUnavailable
	}
	return s.lister.ListPods(ctx, namespace)
}
