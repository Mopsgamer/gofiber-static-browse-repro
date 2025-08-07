package main

import (
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/static"
)

func main() {
	app := fiber.New()

	app.Get("/", func(ctx fiber.Ctx) error {
		return ctx.SendString("navigate to /static. should show js folder.")
	})
	app.Get(`/static*`, static.New(`dist/static`, static.Config{Browse: true}))

	log.Fatal(app.Listen(":3000"))
}
