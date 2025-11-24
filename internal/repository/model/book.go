package model

import (
	"time"

	"gorm.io/gorm"
)

type Book struct {
	ID        uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	Title     string         `gorm:"type:varchar(255);not null" json:"title"`
	Author    string         `gorm:"type:varchar(255);not null" json:"author"`
	Cover     string         `gorm:"type:text" json:"cover"`
	ISBN      string         `gorm:"type:varchar(20);uniqueIndex" json:"isbn"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relationships
	Inventory *Inventory `gorm:"foreignKey:BookID" json:"inventory,omitempty"`
	Loans     []Loan     `gorm:"foreignKey:BookID" json:"loans,omitempty"`
}
