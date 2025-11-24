package mapper

import (
	"library/internal/domain"
	"library/internal/repository/model"
)

func ToDomainAccess(m *model.Access) *domain.Access {
	if m == nil {
		return nil
	}

	return &domain.Access{
		ID:         m.ID,
		AccessName: m.AccessName,
		CreatedAt:  m.CreatedAt,
		UpdatedAt:  m.UpdatedAt,
	}
}
