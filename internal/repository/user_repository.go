package repository

import (
	"errors"
	"library/internal/domain"
	"library/internal/repository/mapper"
	"library/internal/repository/model"

	"gorm.io/gorm"
)

var ErrUserNotFound = errors.New("user not found")

type UserRepository interface {
	FindAllWithRoles() ([]domain.User, error)
	FindByIDWithRole(id uint) (*domain.User, error)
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

func (r *userRepository) FindByIDWithRole(id uint) (*domain.User, error) {
	var userModel model.User
	err := r.db.Preload("Role").First(&userModel, id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	return mapper.ToDomainUser(&userModel), nil
}
