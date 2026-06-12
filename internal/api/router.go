package api

import (
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/mortezakarimi/k8s-mini-explorer/internal/api/handlers"

	_ "github.com/mortezakarimi/k8s-mini-explorer/docs"
)

// RegisterRoutes mounts all HTTP routes on the given Gin engine.
func RegisterRoutes(router *gin.Engine, h *handlers.Handlers) {
	v1 := router.Group("/api/v1")
	{
		v1.GET("/health", h.Health)
		v1.GET("/namespaces/:namespace/pods", h.ListPods)
	}

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
}
