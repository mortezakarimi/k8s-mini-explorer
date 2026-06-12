//go:generate go tool swag init -g main.go -o docs --parseDependency --parseInternal

package main

import (
	"github.com/gin-gonic/gin"

	"github.com/mortezakarimi/k8s-mini-explorer/internal/api"
)

//	@title			K8s Mini Explorer API
//	@version		1.0
//	@description	Inspect resources in a local Minikube cluster
//	@host			localhost:8080
//	@BasePath		/
func main() {
	router := gin.Default()
	api.RegisterRoutes(router)
	router.Run()
}
