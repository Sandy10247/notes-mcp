package notes

import "time"

type Note struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateInput struct {
	Title string
	Body  string
}

type UpdateInput struct {
	ID    string
	Title *string
	Body  *string
}

type ListInput struct {
	Limit  int
	Offset int
}

type ListResult struct {
	Notes  []Note `json:"notes"`
	Limit  int    `json:"limit"`
	Offset int    `json:"offset"`
}
