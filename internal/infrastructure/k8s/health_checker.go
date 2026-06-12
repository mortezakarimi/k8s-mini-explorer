package k8s

import (
	"context"
	"fmt"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"

	"github.com/mortezakarimi/k8s-mini-explorer/internal/domain"
	"github.com/mortezakarimi/k8s-mini-explorer/internal/domain/cluster"
)

// HealthChecker verifies Kubernetes API connectivity.
type HealthChecker struct {
	client  kubernetes.Interface
	cfg     *rest.Config
	context string
}

// NewHealthChecker creates a HealthChecker backed by the given clientset and config.
func NewHealthChecker(client kubernetes.Interface, cfg *rest.Config, context string) *HealthChecker {
	return &HealthChecker{client: client, cfg: cfg, context: context}
}

// Check probes the API server and returns cluster metadata.
func (h *HealthChecker) Check(ctx context.Context) (cluster.HealthStatus, error) {
	if h.client == nil || h.cfg == nil {
		return cluster.HealthStatus{}, domain.ErrClusterUnavailable
	}

	version, err := h.client.Discovery().ServerVersion()
	if err != nil {
		return cluster.HealthStatus{}, fmt.Errorf("%w: %v", domain.ErrClusterUnavailable, err)
	}

	return cluster.HealthStatus{
		Status: cluster.StatusHealthy,
		Cluster: cluster.ClusterInfo{
			Host:          h.cfg.Host,
			Context:       h.context,
			ServerVersion: version.GitVersion,
		},
	}, nil
}
