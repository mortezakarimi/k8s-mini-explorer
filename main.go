//go:generate go tool swag init -g main.go -o docs --parseDependency --parseInternal

package main

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/mortezakarimi/k8s-mini-explorer/internal/api"
	"github.com/mortezakarimi/k8s-mini-explorer/internal/api/handlers"
	"github.com/mortezakarimi/k8s-mini-explorer/internal/domain/cluster"
	"github.com/mortezakarimi/k8s-mini-explorer/internal/domain/pod"
	"github.com/mortezakarimi/k8s-mini-explorer/internal/infrastructure/k8s"
	podservice "github.com/mortezakarimi/k8s-mini-explorer/internal/service/pod"
)

// @title			K8s Mini Explorer API
// @version		1.0
// @description	Inspect resources in a local Minikube cluster
// @host			localhost:8080
// @BasePath		/
func main() {
	var (
		podLister     pod.Lister
		healthChecker cluster.Checker
	)

	cfg, err := k8s.RestConfig()
	if err != nil {
		log.Printf("warning: kubernetes config unavailable: %v", err)
	} else {
		contextName, ctxErr := k8s.CurrentContext()
		if ctxErr != nil {
			log.Printf("warning: kubeconfig context unavailable: %v", ctxErr)
		}

		client, err := k8s.NewClientset(cfg)
		if err != nil {
			log.Printf("warning: kubernetes clientset unavailable: %v", err)
		} else {
			podLister = k8s.NewPodLister(client, time.Now)
			healthChecker = k8s.NewHealthChecker(client, cfg, contextName)
		}
	}

	podSvc := podservice.New(podLister)
	h := handlers.New(podSvc, healthChecker)

	router := gin.Default()
	api.RegisterRoutes(router, h)
	router.Run()
}
