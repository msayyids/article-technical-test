package model

type PaginationInfo struct {
	CurrentPage int `json:"current_page"`
	Total       int `json:"total"`
	TotalPages  int `json:"total_pages"`
}

type Response[T any] struct {
	Message    string          `json:"message"`
	Data       T               `json:"data"`
	Pagination *PaginationInfo `json:"pagination,omitempty"`
}
