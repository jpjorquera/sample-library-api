package repository

import (
	"library/internal/domain"
	"library/internal/repository/mapper"
	"library/internal/repository/model"

	"gorm.io/gorm"
)

type RBACRepository interface {
	GetRoleAccessesByName(roleName string) ([]domain.Access, error)
}

type rbacRepository struct {
	db *gorm.DB
}

func NewRBACRepository(db *gorm.DB) RBACRepository {
	return &rbacRepository{db: db}
}

func (r *rbacRepository) GetRoleAccessesByName(roleName string) ([]domain.Access, error) {
	var role model.Role

	err := r.db.
		Preload("RoleAccess.Access").
		Where("role_name = ?", roleName).
		First(&role).Error

	if err != nil {
		return nil, err
	}

	accesses := make([]domain.Access, 0, len(role.RoleAccess))
	for _, roleAccess := range role.RoleAccess {
		if roleAccess.Access.ID != 0 {
			accesses = append(accesses, *mapper.ToDomainAccess(&roleAccess.Access))
		}
	}

	return accesses, nil
}
