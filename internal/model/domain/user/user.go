package user

import "time"

type User struct {
	Id        string `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id,omitempty"`
	FirstName string
	LastName  string
	Email     string
	CreatedAt time.Time
	UpdatedAt time.Time
	Password  string
}
