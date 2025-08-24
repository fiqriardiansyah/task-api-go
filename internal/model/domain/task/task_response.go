package task

import (
	"task-api-golang/internal/model/domain/user"
	"time"
)

type TaskResponse struct {
	Id          string    `json:"id"`
	Title       string    `json:"title" validate:"required"`
	Description string    `json:"description"`
	Priority    string    `json:"priority"`
	Status      string    `json:"status"`
	Completed   bool      `json:"completed"`
	DueDateAt   time.Time `json:"due_date_at"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	UserId      string    ` json:"-"`
}

type AdminTaskResponse struct {
	Id          string            `json:"id"`
	Title       string            `json:"title" validate:"required"`
	Description string            `json:"description"`
	Priority    string            `json:"priority"`
	Status      string            `json:"status"`
	Completed   bool              `json:"completed"`
	DueDateAt   time.Time         `json:"due_date_at"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	User        user.UserResponse `json:"user"`
}
