package models

// Pod represents a lean view of a Kubernetes pod.
type Pod struct {
	Name   string `json:"name" example:"wordpress-7d4f8b9c6d-xk2lp"`
	Status string `json:"status" example:"Running"`
	Age    string `json:"age" example:"2d"`
}

// DeploymentStatus captures replica metrics for a Kubernetes deployment.
type DeploymentStatus struct {
	Name                string `json:"name" example:"wordpress"`
	TotalReplicas       int32  `json:"totalReplicas" example:"3"`
	ReadyReplicas       int32  `json:"readyReplicas" example:"2"`
	UnavailableReplicas int32  `json:"unavailableReplicas" example:"1"`
}

// Event represents a namespace lifecycle or warning event.
type Event struct {
	Type    string `json:"type" example:"Warning"`
	Reason  string `json:"reason" example:"FailedScheduling"`
	Message string `json:"message" example:"0/1 nodes are available"`
	Age     string `json:"age" example:"5m"`
}

// ServiceHealthPod describes the health of a pod backing a service.
type ServiceHealthPod struct {
	Name   string `json:"name" example:"wordpress-7d4f8b9c6d-xk2lp"`
	Status string `json:"status" example:"Running"`
}

// ServiceHealth assesses network routing and backing pod health for a service.
type ServiceHealth struct {
	Name       string             `json:"name" example:"wordpress"`
	Endpoints  []string           `json:"endpoints" example:"10.244.0.5:80"`
	Pods       []ServiceHealthPod `json:"pods"`
}
