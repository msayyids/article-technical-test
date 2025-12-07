package test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"techincal-test/handler"
	"techincal-test/model"
	"techincal-test/repository"
	"techincal-test/service"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/assert"
)

func setupTestApp(mockDB *sqlx.DB) *fiber.App {
	app := fiber.New()

	articleRepo := repository.NewArticleRepository()
	validate := validator.New()
	articleService := service.NewArticlesService(articleRepo, mockDB, validate)
	articleHandler := handler.NewArticlesHandler(articleService)

	api := app.Group("/api/v1")
	api.Get("/articles", articleHandler.GetArticles)
	api.Post("/articles", articleHandler.CreateArticle)

	return app
}

func TestGetArticles(t *testing.T) {
	db, mock, _ := sqlmock.New()
	sqlxDB := sqlx.NewDb(db, "sqlmock")

	app := setupTestApp(sqlxDB)

	rows := sqlmock.NewRows([]string{
		"id", "title", "body", "author_id", "created_at",
	}).AddRow(
		1, "event a", "pembukaan event a", 2, time.Now(),
	)

	mock.ExpectQuery("SELECT (.+) FROM articles").
		WillReturnRows(rows)

	mock.ExpectQuery("SELECT COUNT").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	req := httptest.NewRequest("GET", "/api/v1/articles?page=1&author=john", nil)
	resp, _ := app.Test(req)

	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestCreateArticle(t *testing.T) {
	db, mock, _ := sqlmock.New()
	sqlxDB := sqlx.NewDb(db, "sqlmock")
	app := setupTestApp(sqlxDB)

	mock.ExpectBegin()

	mock.ExpectExec("INSERT INTO articles").
		WithArgs(1, "event test", "testing event").
		WillReturnResult(sqlmock.NewResult(1, 1))

	mock.ExpectCommit()

	body := model.ArticleRequest{
		AuthorId: 1,
		Title:    "event test",
		Body:     "testing event",
	}

	jsonBody, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/api/v1/articles", bytes.NewReader(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	resp, _ := app.Test(req)

	assert.Equal(t, http.StatusCreated, resp.StatusCode)
}
