package repository

import (
	"library/internal/domain"
	"library/internal/repository/mapper"
	"library/internal/repository/model"

	"gorm.io/gorm"
)

type UserRepository interface {
	FindAllWithRoles() ([]domain.User, error)
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) FindAllWithRoles() ([]domain.User, error) {
	var userModels []model.User
	err := r.db.Preload("Role").Find(&userModels).Error
	if err != nil {
		return nil, err
	}

	return mapper.ToDomainUsers(userModels), nil
}
