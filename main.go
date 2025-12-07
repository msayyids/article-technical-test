package main

import (
	"log"
	"techincal-test/config"
	"techincal-test/handler"
	"techincal-test/repository"
	"techincal-test/route"
	"techincal-test/service"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func main() {
	db := config.DatabaseConnection()
	defer db.Close()

	repository := repository.NewArticleRepository()
	validator := validator.New()
	service := service.NewArticlesService(repository, db, validator)
	handler := handler.NewArticlesHandler(service)

	app := fiber.New(
		fiber.Config{
			ErrorHandler: func(c *fiber.Ctx, err error) error {
				code := fiber.StatusInternalServerError

				if e, ok := err.(*fiber.Error); ok {
					code = e.Code
				}

				return c.Status(code).JSON(
					fiber.Map{
						"status":  "error",
						"message": err.Error(),
					},
				)
			},
		},
	)

	app.Use(recover.New())

	app.Use(
		limiter.New(
			limiter.Config{
				Max:        10,
				Expiration: 1 * time.Second,
				KeyGenerator: func(c *fiber.Ctx) string {
					return c.IP()
				},
				LimitReached: func(c *fiber.Ctx) error {
					return c.Status(fiber.StatusTooManyRequests).JSON(
						fiber.Map{
							"status":  "error",
							"message": "Too many requests",
						},
					)
				},
			},
		),
	)

	route.NewRouter(app, handler)

	log.Fatal(app.Listen(":8081"))
}
