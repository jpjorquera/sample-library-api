package service

import (
	"library/internal/domain"
	"library/internal/repository"
)

type UserService interface {
	GetUsersWithRoles() ([]domain.User, error)
}

type userService struct {
	userRepo repository.UserRepository
}

func NewUserService(userRepo repository.UserRepository) UserService {
	return &userService{userRepo: userRepo}
}

func (s *userService) GetUsersWithRoles() ([]domain.User, error) {
	users, err := s.userRepo.FindAllWithRoles()
	if err != nil {
		return nil, ErrDatabase
	}
	return users, nil
}
