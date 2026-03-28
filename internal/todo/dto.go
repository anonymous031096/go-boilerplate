package todo

import "time"

type CreateRequest struct {
	Title string `json:"title" validate:"required,min=1,max=500"`
}

type UpdateRequest struct {
	Title     *string `json:"title" validate:"omitempty,min=1,max=500"`
	Completed *bool   `json:"completed"`
}

type Response struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Title     string    `json:"title"`
	Completed bool      `json:"completed"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
