package main

import (
	"FeatureFlagsDemo/controllers"
	"FeatureFlagsDemo/services"

	"github.com/gin-gonic/gin"
)

func main() {

	services.InitFeatureFlags()
	//API Endpoints
	r := gin.Default()

	taskController := controllers.NewTaskController()
	taskController.RegisterRoutes(r)

	r.Run("localhost:8090")
}
