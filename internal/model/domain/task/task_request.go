package task

import "time"

type TaskRequest struct {
	UserId      string    `json:"-"`
	Title       string    `json:"title" validate:"omitempty,min=3"`
	Description string    `json:"description"`
	Priority    string    `json:"priority"`
	Status      string    `json:"status"`
	Completed   bool      `json:"completed"`
	DueDateAt   time.Time `json:"due_date_at"`
}

type GetAllTaskQuery struct {
	UserId    string `json:"-"`
	Query     string `json:"query" params:"query"`
	Status    string `json:"status" params:"status"`
	Completed *bool  `json:"completed" params:"completed"`
	Priority  string `json:"priority" params:"priority"`
}
