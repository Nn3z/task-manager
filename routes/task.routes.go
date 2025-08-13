package routes

import (
	task "task/controllers"

	"github.com/gofiber/fiber/v2"
)

func SetupTaskRoutes(app *fiber.App) {
	api := app.Group("/task")

	api.Post("/add", task.AddTask)
	api.Get("/all", task.GetTask)
	api.Put("/complete/:id", task.CompleteTask)
	api.Get("/complete", task.GetTaskComplete)
	api.Get("/incomplete", task.GetTaskIncomplete)
}
