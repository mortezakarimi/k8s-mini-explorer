package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/mortezakarimi/k8s-mini-explorer/internal/api/models"
	"github.com/mortezakarimi/k8s-mini-explorer/internal/domain"
	"github.com/mortezakarimi/k8s-mini-explorer/internal/domain/cluster"
)

// Health godoc
//
//	@Summary		Cluster health check
//	@Description	Verifies Kubernetes API connectivity and returns cluster metadata
//	@Tags			system
//	@Produce		json
//	@Success		200	{object}	models.HealthResponse
//	@Failure		500	{object}	models.ErrorResponse
//	@Failure		503	{object}	models.ErrorResponse
//	@Router			/api/v1/health [get]
func (h *Handlers) Health(c *gin.Context) {
	if h.HealthChecker == nil {
		writeError(c, domain.ErrClusterUnavailable)
		return
	}

	status, err := h.HealthChecker.Check(c.Request.Context())
	if err != nil {
		writeError(c, err)
		return
	}

	c.JSON(http.StatusOK, toHealthResponse(status))
}

func toHealthResponse(status cluster.HealthStatus) models.HealthResponse {
	return models.HealthResponse{
		Status: status.Status,
		Cluster: models.ClusterInfo{
			Host:          status.Cluster.Host,
			Context:       status.Cluster.Context,
			ServerVersion: status.Cluster.ServerVersion,
		},
	}
}
