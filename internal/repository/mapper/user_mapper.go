package mapper

import (
	"library/internal/domain"
	"library/internal/repository/model"
)

func ToDomainUser(m *model.User) *domain.User {
	if m == nil {
		return nil
	}

	user := &domain.User{
		ID:        m.ID,
		Name:      m.Name,
		Email:     m.Email,
		RoleID:    m.RoleID,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}

	if m.Role.ID != 0 {
		user.Role = ToDomainRole(&m.Role)
	}

	return user
}

func ToDomainUsers(models []model.User) []domain.User {
	users := make([]domain.User, len(models))
	for i := range models {
		users[i] = *ToDomainUser(&models[i])
	}
	return users
}

func ToDomainRole(m *model.Role) *domain.Role {
	if m == nil {
		return nil
	}

	return &domain.Role{
		ID:        m.ID,
		RoleName:  m.RoleName,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
}
