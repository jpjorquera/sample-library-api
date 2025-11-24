package domain

import "time"

type Book struct {
	ID             uint      `json:"id"`
	Title          string    `json:"title"`
	Author         string    `json:"author"`
	Cover          string    `json:"cover"`
	ISBN           string    `json:"isbn"`
	TotalCopies    *int      `json:"total_copies,omitempty"`
	AvailableCopies *int     `json:"available_copies,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
