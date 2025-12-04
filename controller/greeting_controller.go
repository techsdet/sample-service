package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"sample-service/service"
)

// GreetingController orchestrates the greeting flows.
type GreetingController struct {
	service service.GreetingService
}

// NewGreetingController builds the controller with dependencies injected.
func NewGreetingController(svc service.GreetingService) *GreetingController {
	return &GreetingController{service: svc}
}

// RegisterRoutes connects HTTP verbs to controller handlers.
func (gc *GreetingController) RegisterRoutes(router gin.IRoutes) {
	router.GET("/greet/:name", gc.GetGreeting)
	router.POST("/greet", gc.CreateGreeting)
}

// GetGreeting returns a greeting using a name path parameter.
func (gc *GreetingController) GetGreeting(ctx *gin.Context) {
	name := ctx.Param("name")
	ctx.JSON(http.StatusOK, gc.service.GetGreeting(name))
}

// CreateGreeting accepts JSON payload to craft a greeting.
func (gc *GreetingController) CreateGreeting(ctx *gin.Context) {
	var payload struct {
		Name string `json:"name" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&payload); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, gc.service.CreateGreeting(service.GreetingInput{Name: payload.Name}))
}

