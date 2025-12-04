package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"sample-service/service"
)

// HealthController exposes platform diagnostics endpoints.
type HealthController struct {
	service service.HealthService
}

// NewHealthController wires up the health controller.
func NewHealthController(svc service.HealthService) *HealthController {
	return &HealthController{service: svc}
}

// RegisterRoutes connects the health endpoints to the router.
func (hc *HealthController) RegisterRoutes(router gin.IRoutes) {
	router.GET("/health", hc.Health)
}

// Health returns service heartbeat data.
func (hc *HealthController) Health(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, hc.service.Status())
}

