package model

import (
	"time"
)

type RoleAccess struct {
	RoleID    uint      `gorm:"primaryKey" json:"role_id"`
	AccessID  uint      `gorm:"primaryKey" json:"access_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Relationships
	Role   Role   `gorm:"foreignKey:RoleID;constraint:OnDelete:CASCADE" json:"role,omitempty"`
	Access Access `gorm:"foreignKey:AccessID;constraint:OnDelete:CASCADE" json:"access,omitempty"`
}

func (RoleAccess) TableName() string {
	return "role_access"
}
