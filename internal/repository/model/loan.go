package model

import (
	"time"

	"gorm.io/gorm"
)

type LoanType string

const (
	LoanTypeBorrow  LoanType = "borrow"
	LoanTypeReserve LoanType = "reserve"
)

type Loan struct {
	ID           uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	BookID       uint           `gorm:"not null;index" json:"book_id"`
	UserID       uint           `gorm:"not null;index" json:"user_id"`
	LoanType     LoanType       `gorm:"type:varchar(20);not null" json:"loan_type"`
	StartDate    time.Time      `gorm:"type:timestamptz;not null" json:"start_date"`
	DueDate      time.Time      `gorm:"type:timestamptz;not null" json:"due_date"`
	ReturnedDate *time.Time     `gorm:"type:timestamptz" json:"returned_date,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relationships
	Book Book `gorm:"foreignKey:BookID;constraint:OnDelete:CASCADE" json:"book,omitempty"`
	User User `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"user,omitempty"`
}
