package models

// ClusterInfo holds metadata about the connected Kubernetes cluster.
type ClusterInfo struct {
	Host          string `json:"host" example:"https://127.0.0.1:6443"`
	Context       string `json:"context" example:"minikube"`
	ServerVersion string `json:"serverVersion" example:"v1.30.0"`
}

// HealthResponse is returned by the cluster health check endpoint.
type HealthResponse struct {
	Status  string      `json:"status" example:"healthy"`
	Cluster ClusterInfo `json:"cluster"`
}
