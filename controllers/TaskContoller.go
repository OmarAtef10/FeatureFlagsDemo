package controllers

import (
	"FeatureFlagsDemo/models"
	"FeatureFlagsDemo/services"
)

func GetAllTasks() map[int]models.Task {
	return services.GetAllTasks()
}

func GetTaskByID(id int) *models.Task {
	return services.GetTaskByID(id)
}

func CreateTask(task models.TaskInsertion) models.Task {
	return services.CreateTask(task)
}

func ToggleTaskCompletion(id int) *models.Task {
	return services.ToggleTaskCompletion(id)
}
