package entity

import "time"

type Article struct {
	Id        string    `json:"id" db:"id"`
	AuthorId  string    `json:"author_id" db:"author_id"`
	Title     string    `json:"title" db:"title"`
	Body      string    `json:"body" db:"body"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}
