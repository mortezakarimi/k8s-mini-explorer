package pod

// Pod is a lean domain view of a Kubernetes pod.
type Pod struct {
	Name   string
	Status string
	Age    string
}
