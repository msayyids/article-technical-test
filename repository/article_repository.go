package repository

import (
	"fmt"
	"techincal-test/entity"

	"github.com/jmoiron/sqlx"
)

type ArticleRepository struct{}

func NewArticleRepository() *ArticleRepository {
	return &ArticleRepository{}

}

func (a *ArticleRepository) Create(db *sqlx.Tx, article *entity.Article) error {
	query := `
        INSERT INTO articles (author_id, title, body, created_at)
        VALUES ($1, $2, $3, NOW())
    `
	_, err := db.Exec(query, article.AuthorId, article.Title, article.Body)
	return err
}

func (a *ArticleRepository) Count(db *sqlx.DB, title, author string) (int, error) {
	baseQuery := `
        SELECT COUNT(*)
        FROM articles a
        JOIN authors u ON u.id = a.author_id
        WHERE 1=1
    `

	args := []interface{}{}
	argIndex := 1

	if title != "" {
		baseQuery += fmt.Sprintf(" AND a.title ILIKE $%d", argIndex)
		args = append(args, "%"+title+"%")
		argIndex++
	}

	if author != "" {
		baseQuery += fmt.Sprintf(" AND u.name ILIKE $%d", argIndex)
		args = append(args, "%"+author+"%")
		argIndex++
	}

	var total int
	err := db.Get(&total, baseQuery, args...)
	return total, err
}

func (a *ArticleRepository) GetArticles(db *sqlx.DB, title, author string, offset int) ([]entity.Article, error) {

	baseQuery := `
        SELECT 
            a.id, a.title, a.body, a.author_id, a.created_at
        FROM articles a
        JOIN authors u ON u.id = a.author_id
        WHERE 1=1
    `

	args := []interface{}{}
	argIndex := 1

	if title != "" {
		baseQuery += fmt.Sprintf(" AND a.title ILIKE $%d", argIndex)
		args = append(args, "%"+title+"%")
		argIndex++
	}

	if author != "" {
		baseQuery += fmt.Sprintf(" AND u.name ILIKE $%d", argIndex)
		args = append(args, "%"+author+"%")
		argIndex++
	}

	baseQuery += fmt.Sprintf(" ORDER BY a.created_at DESC LIMIT 10 OFFSET $%d", argIndex)
	args = append(args, offset)

	var articles []entity.Article
	err := db.Select(&articles, baseQuery, args...)
	if err != nil {
		fmt.Println("Repo error:", err)
		return nil, err
	}

	return articles, nil
}
