package handler

import (
	"strconv"
	"techincal-test/entity"
	"techincal-test/model"
	"techincal-test/service"

	"github.com/gofiber/fiber/v2"
)

type ArticlesHandler struct {
	ArticleService *service.ArticlesService
}

func NewArticlesHandler(as *service.ArticlesService) *ArticlesHandler {
	return &ArticlesHandler{
		ArticleService: as,
	}
}

func (ah *ArticlesHandler) CreateArticle(c *fiber.Ctx) error {
	request := new(model.ArticleRequest)

	if err := c.BodyParser(request); err != nil {
		return fiber.ErrBadRequest
	}
	if err := ah.ArticleService.CreateArticle(request); err != nil {
		return fiber.ErrInternalServerError
	}

	return c.Status(fiber.StatusCreated).JSON(
		fiber.Map{
			"code":    fiber.StatusCreated,
			"message": "created",
		},
	)
}

func (ah *ArticlesHandler) GetArticles(c *fiber.Ctx) error {
	search := c.Query("title", "")
	author := c.Query("author", "")
	pageStr := c.Query("page", "1")

	page, _ := strconv.Atoi(pageStr)

	articles, total, err := ah.ArticleService.GetArticles(search, author, page)
	if err != nil {
		return err
	}

	limit := 10
	totalPages := (total + limit - 1) / limit

	response := model.Response[[]entity.Article]{
		Message: "success",
		Data:    articles,
		Pagination: &model.PaginationInfo{
			CurrentPage: page,
			Total:       total,
			TotalPages:  totalPages,
		},
	}

	return c.Status(fiber.StatusOK).JSON(response)
}
