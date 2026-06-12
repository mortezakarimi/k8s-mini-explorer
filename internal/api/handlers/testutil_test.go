package handlers_test

import (
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/mortezakarimi/k8s-mini-explorer/internal/api"
	"github.com/mortezakarimi/k8s-mini-explorer/internal/api/handlers"
	"github.com/mortezakarimi/k8s-mini-explorer/internal/domain/cluster"
	"github.com/mortezakarimi/k8s-mini-explorer/internal/domain/pod"
)

func setupRouter(t *testing.T, lister pod.Lister, health cluster.Checker) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	router := gin.New()
	api.RegisterRoutes(router, handlers.New(lister, health))
	return router
}
