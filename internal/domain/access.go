package domain

import "time"

type Access struct {
	ID         uint      `json:"id"`
	AccessName string    `json:"access_name"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
