package k8s

import (
	"os"
	"path/filepath"

	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

// RestConfig resolves Kubernetes configuration from the environment.
// Order: KUBECONFIG env → ~/.kube/config → in-cluster config.
func RestConfig() (*rest.Config, error) {
	if kubeconfig := os.Getenv("KUBECONFIG"); kubeconfig != "" {
		if cfg, err := clientcmd.BuildConfigFromFlags("", kubeconfig); err == nil {
			return cfg, nil
		}
	}

	home, err := os.UserHomeDir()
	if err == nil {
		defaultPath := filepath.Join(home, ".kube", "config")
		if cfg, err := clientcmd.BuildConfigFromFlags("", defaultPath); err == nil {
			return cfg, nil
		}
	}

	return rest.InClusterConfig()
}
