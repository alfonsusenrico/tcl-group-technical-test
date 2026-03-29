package store

import (
	"fmt"
	"sync"
	"testing"

	"stability-test-task-api/models"
)

func TestStoreConcurrentAccess(t *testing.T) {
	ResetTasks()

	var wg sync.WaitGroup

	for i := 3; i <= 40; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			_ = AddTask(models.Task{
				ID:    id,
				Title: fmt.Sprintf("task-%d", id),
				Done:  false,
			})
		}(i)
	}

	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = GetAllTasks()
			_, _ = GetTaskByID(1)
		}()
	}

	for i := 1; i <= 20; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			_ = DeleteTask(id)
		}(i)
	}

	wg.Wait()
}
