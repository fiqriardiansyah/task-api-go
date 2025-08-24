package role

import "time"

type Role struct {
	Id        string    `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id,omitempty"`
	Name      string    `gorm:"type:varchar;not null;unique" json:"name"`
	AltName   string    `json:"alt_name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
