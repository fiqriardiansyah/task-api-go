package user_role

import "time"

type UserRole struct {
	Id        string    `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	UserId    string    `json:"user_id"`
	RoleId    string    `json:"role_id`
}
