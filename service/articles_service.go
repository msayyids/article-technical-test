package service

import (
	"techincal-test/entity"
	"techincal-test/model"
	"techincal-test/repository"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/jmoiron/sqlx"
)

type ArticlesService struct {
	ArticleRepository *repository.ArticleRepository
	Db                *sqlx.DB
	Validate          *validator.Validate
}

func NewArticlesService(ar *repository.ArticleRepository, db *sqlx.DB, v *validator.Validate) *ArticlesService {
	return &ArticlesService{ArticleRepository: ar, Db: db, Validate: v}
}

func (service *ArticlesService) CreateArticle(articleRequest *model.ArticleRequest) error {
	tx, err := service.Db.Beginx()
	if err != nil {
		return fiber.ErrInternalServerError
	}

	defer tx.Rollback()

	if err := service.Validate.Struct(articleRequest); err != nil {
		return fiber.ErrBadRequest
	}

	article := &entity.Article{
		AuthorId:  articleRequest.AuthorId,
		Title:     articleRequest.Title,
		Body:      articleRequest.Body,
		CreatedAt: time.Now(),
	}

	if err := service.ArticleRepository.Create(tx, article); err != nil {
		return fiber.ErrInternalServerError
	}

	if err := tx.Commit(); err != nil {
		return fiber.ErrInternalServerError
	}
	return nil

}

func (service *ArticlesService) GetArticles(title string, author string, page int) ([]entity.Article, int, error) {

	if page < 1 {
		page = 1
	}

	limit := 10
	offset := (page - 1) * limit

	articles, err := service.ArticleRepository.GetArticles(service.Db, title, author, offset)
	if err != nil {
		return nil, 0, fiber.ErrInternalServerError
	}

	total, err := service.ArticleRepository.Count(service.Db, title, author)
	if err != nil {
		return nil, 0, fiber.ErrInternalServerError
	}

	return articles, total, nil
}
