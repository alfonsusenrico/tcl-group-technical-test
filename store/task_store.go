package store

import (
	"errors"
	"sync"

	"stability-test-task-api/models"
)

var ErrTaskAlreadyExists = errors.New("task already exists")

var initialTasks = []models.Task{
	{ID: 1, Title: "Learn Go", Done: false},
	{ID: 2, Title: "Build API", Done: false},
}

var (
	mu    sync.RWMutex
	tasks = cloneTasks(initialTasks)
)

func cloneTasks(src []models.Task) []models.Task {
	dst := make([]models.Task, len(src))
	copy(dst, src)
	return dst
}

func ResetTasks() {
	mu.Lock()
	defer mu.Unlock()

	tasks = cloneTasks(initialTasks)
}

func GetAllTasks() []models.Task {
	mu.RLock()
	defer mu.RUnlock()

	return cloneTasks(tasks)
}

func GetTaskByID(id int) (models.Task, bool) {
	mu.RLock()
	defer mu.RUnlock()

	for _, task := range tasks {
		if task.ID == id {
			return task, true
		}
	}

	return models.Task{}, false
}

func AddTask(task models.Task) error {
	mu.Lock()
	defer mu.Unlock()

	for _, existingTask := range tasks {
		if existingTask.ID == task.ID {
			return ErrTaskAlreadyExists
		}
	}

	tasks = append(tasks, task)
	return nil
}

func DeleteTask(id int) bool {
	mu.Lock()
	defer mu.Unlock()

	for i, task := range tasks {
		if task.ID == id {
			tasks = append(tasks[:i], tasks[i+1:]...)
			return true
		}
	}

	return false
}
