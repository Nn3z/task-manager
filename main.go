package main

import (
	"log"
	"os"
	"task/config"
	routes "task/routes"

	"github.com/gofiber/fiber/v2"
	_ "github.com/lib/pq"
)

func main() {
	config.ConnectDB()
	app := fiber.New()

	routes.SetupTaskRoutes(app)

	log.Fatal(app.Listen(":" + os.Getenv("PORT")))
}
