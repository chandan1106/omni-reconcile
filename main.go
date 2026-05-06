package main

import (
	"log"
	"os/exec"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/html"
)

func main() {
	app := fiber.New(fiber.Config{
		Views: html.New("./templates", ".html"),
	})
	app.Use(logger.New())

	app.Get("/", func(c *fiber.Ctx) error {
		return c.Render("index", fiber.Map{})
	})

	app.Post("/api/v1/reconcile", func(c *fiber.Ctx) error {
		cmd := exec.Command("python3", "agent/sandbox.py")
		out, _ := cmd.CombinedOutput()
		return c.Send(out)
	})

	log.Fatal(app.Listen(":3000"))
}
