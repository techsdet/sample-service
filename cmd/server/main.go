package main

import (
	"log"
	"os"

	"sample-service/controller"
	"sample-service/router"
	"sample-service/service"
)

func main() {
	healthService := service.NewHealthService()
	greetingService := service.NewGreetingService()

	healthController := controller.NewHealthController(healthService)
	greetingController := controller.NewGreetingController(greetingService)

	engine := router.Setup(healthController, greetingController)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	if err := engine.Run(":" + port); err != nil {
		log.Fatalf("unable to start server: %v", err)
	}
}

