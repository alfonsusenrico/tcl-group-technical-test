package main

import (
	"log"

	"stability-test-task-api/handlers"

	"github.com/gofiber/fiber/v2"
)

func NewApp() *fiber.App {
	app := fiber.New(fiber.Config{
		ErrorHandler: handlers.ErrorHandler,
	})

	app.Get("/tasks", handlers.GetTasks)
	app.Get("/tasks/:id", handlers.GetTask)
	app.Post("/tasks", handlers.CreateTask)
	app.Delete("/tasks/:id", handlers.DeleteTask)

	return app
}

func run() error {
	return NewApp().Listen(":3000")
}

func mustRun() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
