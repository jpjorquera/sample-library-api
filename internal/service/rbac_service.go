package service

import (
	"library/internal/domain"
	"library/internal/repository"
)

type RBACService interface {
	HasRoleAccess(roleName string, accessName string) (bool, error)
}

type rbacService struct {
	rbacRepo repository.RBACRepository
}

func NewRBACService(rbacRepo repository.RBACRepository) RBACService {
	return &rbacService{rbacRepo: rbacRepo}
}

func (s *rbacService) HasRoleAccess(roleName string, accessName string) (bool, error) {
	accesses, err := s.rbacRepo.GetRoleAccessesByName(roleName)
	if err != nil {
		return false, ErrDatabase
	}
	return hasAccessName(accesses, accessName), nil
}

func hasAccessName(accesses []domain.Access, accessName string) bool {
	for _, access := range accesses {
		if access.AccessName == accessName {
			return true
		}
	}
	return false
}
