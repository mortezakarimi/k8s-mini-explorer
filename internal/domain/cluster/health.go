package cluster

import "context"

const StatusHealthy = "healthy"

// ClusterInfo holds metadata about the connected Kubernetes cluster.
type ClusterInfo struct {
	Host          string
	Context       string
	ServerVersion string
}

// HealthStatus is the result of a cluster connectivity check.
type HealthStatus struct {
	Status  string
	Cluster ClusterInfo
}

// Checker defines the port for verifying Kubernetes API connectivity.
type Checker interface {
	Check(ctx context.Context) (HealthStatus, error)
}
