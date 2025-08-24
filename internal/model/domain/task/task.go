package task

import (
	"task-api-golang/internal/model/domain/user"
	"time"
)

type Task struct {
	Id          string    `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id,omitempty"`
	Title       string    `json:"title" validate:"required"`
	Description string    `json:"description"`
	Priority    string    `json:"priority"`
	Status      string    `gorm:"default:'pending'" json:"status"`  //pending, in-progress, completed, archived
	DueDateAt   time.Time `gorm:"default:now()" json:"due_date_at"` // only in-progress task that will notify overdue
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Completed   bool      `json:"completed"`

	UserId string     `gorm:"type:uuid;not null" json:"user_id"`
	User   *user.User `gorm:"foreignKey:UserId;references:Id" json:"user,omitempty"`
}

type TaskStatus int

const (
	Pending TaskStatus = iota
	InProgress
	Completed
	Archived
)

func (s TaskStatus) String() string {
	switch s {
	case Pending:
		return "pending"
	case InProgress:
		return "in-progress"
	case Completed:
		return "completed"
	case Archived:
		return "archived"
	default:
		return ""
	}
}
