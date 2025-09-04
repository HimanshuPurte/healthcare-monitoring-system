package main

import (
	"log"
	"project/handlers"
	"project/internal/database"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/template/html/v2"
)

func main() {

	if err := database.InitDB(); err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}
	defer database.DB.Close()
	engine := html.New("./views", ".html") //this folder and file type

	app := fiber.New(
		fiber.Config{
			Views: engine,
		},
	)

	// Serve static files (like CSS)
	app.Static("/", "./web")

	app.Get("/", func(c *fiber.Ctx) error {
		return c.Render("dashboard", nil)
	})
	app.Get("/login", func(c *fiber.Ctx) error {
		return c.Render("login", nil)
	})
	app.Get("/register", func(c *fiber.Ctx) error {
		return c.Render("register", nil)
	})

	app.Get("/dashboard", func(c *fiber.Ctx) error {
		return c.Render("dashboard", nil)
	})

	app.Post("/register", handlers.Register)
	app.Post("/login", handlers.Login)

	log.Println("Server starting on port 8080...")
	log.Fatal(app.Listen(":8080"))
}
