package handlers

import (
	"errors"
	"strings"

	"stability-test-task-api/models"
	"stability-test-task-api/store"

	"github.com/gofiber/fiber/v2"
)

type createTaskRequest struct {
	ID    *int    `json:"id"`
	Title *string `json:"title"`
	Done  *bool   `json:"done"`
}

func GetTasks(c *fiber.Ctx) error {
	tasks := store.GetAllTasks()
	return c.JSON(tasks)
}

func GetTask(c *fiber.Ctx) error {
	id, err := parseTaskID(c.Params("id"))
	if err != nil {
		return err
	}

	task, found := store.GetTaskByID(id)
	if !found {
		return notFound("task_not_found", "task not found", nil)
	}

	return c.JSON(task)
}

func CreateTask(c *fiber.Ctx) error {
	var req createTaskRequest
	if err := parseJSONBody(c, &req); err != nil {
		return err
	}

	if req.ID == nil || *req.ID <= 0 {
		return badRequest("invalid_task_id", "id must be a positive integer", nil)
	}

	if req.Title == nil {
		return badRequest("missing_task_title", "title is required", nil)
	}

	title := strings.TrimSpace(*req.Title)
	if title == "" {
		return badRequest("invalid_task_title", "title must not be empty", nil)
	}

	task := models.Task{
		ID:    *req.ID,
		Title: title,
		Done:  req.Done != nil && *req.Done,
	}

	if err := store.AddTask(task); err != nil {
		if errors.Is(err, store.ErrTaskAlreadyExists) {
			return conflict("task_already_exists", "task with the same id already exists", err)
		}

		return err
	}

	return c.Status(fiber.StatusCreated).JSON(task)
}

func DeleteTask(c *fiber.Ctx) error {
	id, err := parseTaskID(c.Params("id"))
	if err != nil {
		return err
	}

	if !store.DeleteTask(id) {
		return notFound("task_not_found", "task not found", nil)
	}

	return c.JSON(messageResponse{Message: "task deleted"})
}
