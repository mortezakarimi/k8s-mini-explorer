package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/mortezakarimi/k8s-mini-explorer/internal/api/models"
	"github.com/mortezakarimi/k8s-mini-explorer/internal/domain"
)

func writeError(c *gin.Context, err error) {
	switch {
	case domain.IsInvalidNamespace(err):
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Code:    "invalid_namespace",
			Message: "namespace is required",
		})
	case domain.IsNamespaceNotFound(err):
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			Code:    "not_found",
			Message: "namespace not found",
		})
	case domain.IsForbidden(err):
		c.JSON(http.StatusForbidden, models.ErrorResponse{
			Code:    "forbidden",
			Message: "access denied",
		})
	case domain.IsClusterUnavailable(err):
		c.JSON(http.StatusServiceUnavailable, models.ErrorResponse{
			Code:    "cluster_unavailable",
			Message: "kubernetes cluster is unavailable",
		})
	default:
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Code:    "internal_error",
			Message: "an unexpected error occurred",
		})
	}
}
