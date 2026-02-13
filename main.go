package main

import (
	"FeatureFlagsDemo/controllers"

	"github.com/gin-gonic/gin"
)

func main() {

	//API Endpoints
	r := gin.Default()

	taskController := controllers.NewTaskController()
	taskController.RegisterRoutes(r)

	r.Run()
}
