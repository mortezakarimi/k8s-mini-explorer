package handlers

import (
	"github.com/mortezakarimi/k8s-mini-explorer/internal/domain/cluster"
	"github.com/mortezakarimi/k8s-mini-explorer/internal/domain/pod"
)

// Handlers groups HTTP handlers and their dependencies.
type Handlers struct {
	Pods          pod.Lister
	HealthChecker cluster.Checker
}

// New creates Handlers with the given dependencies.
func New(pods pod.Lister, health cluster.Checker) *Handlers {
	return &Handlers{Pods: pods, HealthChecker: health}
}
