package main

import (
	"log"

	"github.com/gofiber/fiber/v3"
)

func main() {
	// Create a Fiber instance
	app := fiber.New()

	// Route => handler
app.Get("/", func(c fiber.Ctx) error {
		return c.SendString("Hello, Leapcell!")
	})

	// Get the port provided by Leapcell, defaulting to 8080 for local execution
	port := "8080"

	// Start the server
	log.Fatal(app.Listen(":" + port))
}
