//go:generate go tool swag init -g main.go -o docs --parseDependency --parseInternal

package main

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/mortezakarimi/k8s-mini-explorer/internal/api"
	"github.com/mortezakarimi/k8s-mini-explorer/internal/api/handlers"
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
	var podLister pod.Lister

	cfg, err := k8s.RestConfig()
	if err != nil {
		log.Printf("warning: kubernetes config unavailable: %v", err)
	} else {
		client, err := k8s.NewClientset(cfg)
		if err != nil {
			log.Printf("warning: kubernetes clientset unavailable: %v", err)
		} else {
			podLister = k8s.NewPodLister(client, time.Now)
		}
	}

	podSvc := podservice.New(podLister)
	h := handlers.New(podSvc)

	router := gin.Default()
	api.RegisterRoutes(router, h)
	router.Run()
}
