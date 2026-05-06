package main

import (
	"log"
	"os/exec"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/template/html/v2"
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
		out, err := cmd.CombinedOutput()
		if err != nil {
			return c.Status(500).SendString(err.Error() + "\n" + string(out))
		}
		c.Set("Content-Type", "application/json")
		return c.Send(out)
	})

	log.Fatal(app.Listen(":3000"))
}
