package model

import (
	"time"
)

type Inventory struct {
	BookID    uint      `gorm:"primaryKey" json:"book_id"`
	Quantity  int       `gorm:"type:integer;not null;default:0" json:"quantity"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Relationships
	Book Book `gorm:"foreignKey:BookID;constraint:OnDelete:CASCADE" json:"book,omitempty"`
}

func (Inventory) TableName() string {
	return "inventory"
}
