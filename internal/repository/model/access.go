package model

import (
	"time"

	"gorm.io/gorm"
)

type Access struct {
	ID         uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	AccessName string         `gorm:"type:varchar(100);uniqueIndex;not null" json:"access_name"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relationships
	RoleAccess []RoleAccess `gorm:"foreignKey:AccessID" json:"role_access,omitempty"`
}

func (Access) TableName() string {
	return "access"
}
