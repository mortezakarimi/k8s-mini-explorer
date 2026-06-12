package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/mortezakarimi/k8s-mini-explorer/internal/api/models"
)

// Ping godoc
//
//	@Summary		Liveness check
//	@Description	Returns a pong message to verify the service is running
//	@Tags			system
//	@Produce		json
//	@Success		200	{object}	models.PingResponse
//	@Failure		500	{object}	models.ErrorResponse
//	@Router			/api/v1/ping [get]
func (h *Handlers) Ping(c *gin.Context) {
	c.JSON(http.StatusOK, models.PingResponse{Message: "pong"})
}
