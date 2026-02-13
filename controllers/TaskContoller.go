package controllers

import (
	"FeatureFlagsDemo/models"
	"FeatureFlagsDemo/services"
	"fmt"

	"github.com/gin-gonic/gin"
)

type TaskController struct{}

// NewTaskController creates a new instance of TaskController
func NewTaskController() *TaskController {
	return &TaskController{}
}

// GetAll retrieves all tasks and returns them as JSON
func (tc *TaskController) GetAll(c *gin.Context) {
	c.JSON(200, gin.H{"message": services.GetAllTasks()})
}

// Create accepts a JSON payload to create a new task and returns the created task as JSON
func (tc *TaskController) Create(c *gin.Context) {

	if !services.FF.IsEnabled("task_create_enabled") {
		c.JSON(403, gin.H{"error": "Task creation is disabled"})
		return
	}

	var taskInput models.TaskInsertion
	if err := c.ShouldBindJSON(&taskInput); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	newTask := services.CreateTask(taskInput)
	c.JSON(201, gin.H{"message": newTask})
}

// Toggle accepts a task ID as a URL parameter,
// toggles the completion status of the task, and returns the updated task as JSON
func (tc *TaskController) Toggle(c *gin.Context) {

	if !services.FF.IsEnabled("task_toggle_enabled") {
		c.JSON(403, gin.H{"error": "Toggle Task is disabled"})
		return
	}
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
