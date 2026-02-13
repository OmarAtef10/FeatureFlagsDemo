package controllers

import (
	"FeatureFlagsDemo/models"
	"FeatureFlagsDemo/services"
	"fmt"

	"github.com/gin-gonic/gin"
)

type TaskController struct{}

func NewTaskController() *TaskController {
	return &TaskController{}
}

func (tc *TaskController) GetAll(c *gin.Context) {
	c.JSON(200, gin.H{"message": services.GetAllTasks()})
}

func (tc *TaskController) Create(c *gin.Context) {
	var taskInput models.TaskInsertion
	if err := c.ShouldBindJSON(&taskInput); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	newTask := services.CreateTask(taskInput)
	c.JSON(201, gin.H{"message": newTask})
}

func (tc *TaskController) Toggle(c *gin.Context) {
	var id int
	_, err := fmt.Sscanf(c.Param("id"), "%d", &id)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid task ID"})
		return
	}
	updatedTask := services.ToggleTaskCompletion(id)
	if updatedTask == nil {
		c.JSON(404, gin.H{"error": "Task not found"})
		return
	}
	c.JSON(200, gin.H{"message": updatedTask})
}

// RegisterRoutes sets up the routes for task-related endpoints
func (tc *TaskController) RegisterRoutes(r *gin.Engine) {
	tasks := r.Group("/tasks")
	{
		tasks.GET("", tc.GetAll)
		tasks.POST("", tc.Create)
		tasks.PUT("/:id/toggle", tc.Toggle)
	}
}
