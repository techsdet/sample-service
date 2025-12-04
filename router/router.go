package router

import (
	"github.com/gin-gonic/gin"

	"sample-service/controller"
)

// Setup builds the gin engine and wires routes to controllers.
func Setup(
	healthController *controller.HealthController,
	greetingController *controller.GreetingController,
) *gin.Engine {
	engine := gin.Default()

	api := engine.Group("/api/v1")
	healthController.RegisterRoutes(api)
	greetingController.RegisterRoutes(api)

	return engine
}

