package pod

import "context"

// Lister defines the port for listing pods in a namespace.
type Lister interface {
	ListPods(ctx context.Context, namespace string) ([]Pod, error)
}
