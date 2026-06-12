package handlers

import (
	"github.com/mortezakarimi/k8s-mini-explorer/internal/domain/pod"
)

// Handlers groups HTTP handlers and their dependencies.
type Handlers struct {
	Pods pod.Lister
}

// New creates Handlers with the given pod lister.
func New(pods pod.Lister) *Handlers {
	return &Handlers{Pods: pods}
}
