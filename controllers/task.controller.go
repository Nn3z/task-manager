package controllers

import (
	"database/sql"
	"log"
	"task/config"
	"task/models"
	"task/utils"

	"github.com/gofiber/fiber/v2"
)

func AddTask(c *fiber.Ctx) error {
	db := config.GetDB()
	var task models.Task

	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Database connection is not established",
		})
	}
	if err := c.BodyParser(&task); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Failed to parse request body",
		})
	}

	if task.Title == "" || task.Priority == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Title and Priority are required",
		})
	}

	if task.Priority != "ligero" && task.Priority != "medio" && task.Priority != "urgente" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Priority must be 'ligero', 'medio', or 'urgente'",
		})
	}

	id, errorr := utils.GenerateRandomID(16)
	if errorr != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to generate task ID",
		})
	}

	log.Println("id generado", id)

	data := map[string]interface{}{
		"id":       id,
		"title":    task.Title,
		"priority": task.Priority,
		"state":    true,
	}

	query, values := utils.ParseInsertArray("task", data)

	err := db.QueryRow(query, values...).Scan(&task.ID)

	log.Println(err)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to insert task into database",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Task created successfully",
		"task": fiber.Map{
			"id":       task.ID,
			"title":    task.Title,
			"priority": task.Priority,
			"status":   task.State,
		},
	})
}

func CompleteTask(c *fiber.Ctx) error {
	db := config.GetDB()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Database connection is not established",
		})
	}

	taskId := c.Params("id")
	if taskId == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Task ID is required",
		})
	}

	var existingTask models.Task
	err := db.QueryRow(`SELECT title FROM task WHERE id = $1`, taskId).Scan(&existingTask.Title)
	if err == sql.ErrNoRows {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message": "task not found",
		})
	} else if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to retrieve task",
			"error":   err.Error(),
		})
	}

	if existingTask.State == true {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"messae": "The task is now complete",
		})
	}

	data := map[string]interface{}{
		"state": false,
	}

	condition := map[string]interface{}{
		"id": taskId,
	}

	query, values := utils.ParseUpdateArray("task", data, condition)

	_, err = db.Exec(query, values...)

	if err != nil {
		log.Println("error updating task")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to updated task",
		})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Task Updated",
	})

}

func GetTask(c *fiber.Ctx) error {
	db := config.GetDB()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Database connection is not established",
		})
	}

	var tasks []models.Task

	sqlStatement := `SELECT * FROM task`

	rows, err := db.Query(sqlStatement)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Falied to fetch task",
			"error":   err.Error(),
		})
	}

	defer rows.Close()

	for rows.Next() {
		var task models.Task
		err = rows.Scan(&task.ID, &task.Title, &task.Priority, &task.State)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to scan task",
				"error":   err.Error(),
			})
		}
		tasks = append(tasks, task)
	}
	return c.JSON(tasks)
}

func GetTaskComplete(c *fiber.Ctx) error {
	db := config.GetDB()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Database connect is not established",
		})
	}
	var tasks []models.Task

	sqlStatement := `SELECT * FROM task WHERE state = FALSE	`

	rows, err := db.Query(sqlStatement)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to fetch tasks",
			"error":   err.Error(),
		})
	}

	defer rows.Close()

	for rows.Next() {
		var task models.Task
		err = rows.Scan(&task.ID, &task.Title, &task.Priority, &task.State)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Filed to scan tasks",
				"error":   err.Error(),
			})
		}
		tasks = append(tasks, task)
	}
	return c.JSON(tasks)
}
func GetTaskIncomplete(c *fiber.Ctx) error {
	db := config.GetDB()
	if db == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Database connect is not established",
		})
	}
	var tasks []models.Task

	sqlStatement := `SELECT * FROM task WHERE state = TRUE`

	rows, err := db.Query(sqlStatement)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to fetch tasks",
			"error":   err.Error(),
		})
	}

	defer rows.Close()

	for rows.Next() {
		var task models.Task
		err = rows.Scan(&task.ID, &task.Title, &task.Priority, &task.State)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Filed to scan tasks",
				"error":   err.Error(),
			})
		}
		tasks = append(tasks, task)
	}
	return c.JSON(tasks)
}
