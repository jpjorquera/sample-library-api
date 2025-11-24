package domain

import "time"

type Loan struct {
	ID           uint       `json:"id"`
	BookID       uint       `json:"book_id"`
	UserID       uint       `json:"user_id"`
	LoanType     string     `json:"loan_type"`
	StartDate    time.Time  `json:"start_date"`
	DueDate      time.Time  `json:"due_date"`
	ReturnedDate *time.Time `json:"returned_date,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

