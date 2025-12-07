package model

type ArticleRequest struct {
	AuthorId int    `json:"author_id" validate:"required"`
	Title    string `json:"title" validate:"required"`
	Body     string `json:"body" validate:"required"`
}
type Author struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
}

type ArticleResponse struct {
	Id        int    `json:"id"`
	Author    Author `json:"author"`
	Title     string `json:"title"`
	Body      string `json:"body"`
	CreatedAt string `json:"created_at"`
}
