package route

import (
	"techincal-test/handler"

	"github.com/gofiber/fiber/v2"
)

func NewRouter(app *fiber.App, articleHandler *handler.ArticlesHandler) {
	api := app.Group("/api")
	v1 := api.Group("/v1")

	articles := v1.Group("/articles")

	articles.Post("/", articleHandler.CreateArticle)
	articles.Get("/", articleHandler.GetArticles)
}
