package services

import "FeatureFlagsDemo/models"

var tasks = map[int]models.Task{}

func init() {
	tasks[1] = models.Task{ID: 1, TaskInsertion: models.TaskInsertion{
		Title: "Task 1", Description: "Description for Task 1",
	}, Completed: false}
	tasks[2] = models.Task{ID: 2, TaskInsertion: models.TaskInsertion{
		Title: "Task 2", Description: "Description for Task 2",
	}, Completed: true}
}

func GetAllTasks() map[int]models.Task {
	return tasks
}

func GetTaskByID(id int) *models.Task {
	task, exists := tasks[id]
	if !exists {
		return nil
	}
	return &task
}

func CreateTask(task models.TaskInsertion) models.Task {
	var newTask models.Task
	newTask.ID = len(tasks) + 1
	newTask.TaskInsertion = task
	newTask.Completed = false
	tasks[newTask.ID] = newTask
	return newTask
}

func ToggleTaskCompletion(id int) *models.Task {
	task, exists := tasks[id]
	if !exists {
		return nil
	}
	task.Completed = !task.Completed
	tasks[id] = task
	return &task
}
