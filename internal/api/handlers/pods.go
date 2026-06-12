package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/mortezakarimi/k8s-mini-explorer/internal/api/models"
	domainpod "github.com/mortezakarimi/k8s-mini-explorer/internal/domain/pod"
)

// ListPods godoc
//
//	@Summary		List pods in a namespace
//	@Description	Returns pod name, status, and age for all pods in the given namespace
//	@Tags			pods
//	@Produce		json
//	@Param			namespace	path	string	true	"Kubernetes namespace"
//	@Success		200			{array}	models.Pod
//	@Failure		400			{object}	models.ErrorResponse
//	@Failure		403			{object}	models.ErrorResponse
//	@Failure		404			{object}	models.ErrorResponse
//	@Failure		500			{object}	models.ErrorResponse
//	@Failure		503			{object}	models.ErrorResponse
//	@Router			/api/v1/namespaces/{namespace}/pods [get]
func (h *Handlers) ListPods(c *gin.Context) {
	namespace := c.Param("namespace")

	pods, err := h.Pods.ListPods(c.Request.Context(), namespace)
	if err != nil {
		writeError(c, err)
		return
	}

	response := make([]models.Pod, len(pods))
	for i, p := range pods {
		response[i] = toModelPod(p)
	}
	c.JSON(http.StatusOK, response)
}

func toModelPod(p domainpod.Pod) models.Pod {
	return models.Pod{
		Name:   p.Name,
		Status: p.Status,
		Age:    p.Age,
	}
}
