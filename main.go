package main

import (
	"FeatureFlagsDemo/controllers"
	"FeatureFlagsDemo/models"
	"fmt"

	"github.com/gin-gonic/gin"
)

func main() {

	//API Endpoints
	r := gin.Default()

	r.GET("/tasks", func(c *gin.Context) {

		c.JSON(200, gin.H{
			"message": controllers.GetAllTasks(),
		})
	})

	r.POST("/tasks", func(c *gin.Context) {
		var taskInput models.TaskInsertion
		if err := c.ShouldBindJSON(&taskInput); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		newTask := controllers.CreateTask(taskInput)
		c.JSON(201, gin.H{
			"message": newTask,
		})

	})

	// Toggle task completion status
	r.PUT("/tasks/:id/toggle", func(c *gin.Context) {
		idParam := c.Param("id")
		var id int
		_, err := fmt.Sscanf(idParam, "%d", &id)
		if err != nil {
			c.JSON(400, gin.H{"error": "Invalid task ID"})
			return
		}
		updatedTask := controllers.ToggleTaskCompletion(id)
		if updatedTask == nil {
			c.JSON(404, gin.H{"error": "Task not found"})
			return
		}
		c.JSON(200, gin.H{
			"message": updatedTask,
		})

	})

	err := r.Run()
	if err != nil {
		return
	} // default :8080
}
