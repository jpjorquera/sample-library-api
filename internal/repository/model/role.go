package model

import (
	"time"

	"gorm.io/gorm"
)

type Role struct {
	ID        uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	RoleName  string         `gorm:"type:varchar(100);uniqueIndex;not null" json:"role_name"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	// Relationships
	Users      []User       `gorm:"foreignKey:RoleID" json:"users,omitempty"`
	RoleAccess []RoleAccess `gorm:"foreignKey:RoleID" json:"role_access,omitempty"`
}
