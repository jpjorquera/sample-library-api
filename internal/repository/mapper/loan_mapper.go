package mapper

import (
	"library/internal/domain"
	"library/internal/repository/model"
)

func ToDomainLoan(m *model.Loan) *domain.Loan {
	if m == nil {
		return nil
	}

	loan := &domain.Loan{
		ID:           m.ID,
		BookID:       m.BookID,
		UserID:       m.UserID,
		LoanType:     string(m.LoanType),
		StartDate:    m.StartDate,
		DueDate:      m.DueDate,
		ReturnedDate:  m.ReturnedDate,
		CreatedAt:    m.CreatedAt,
		UpdatedAt:    m.UpdatedAt,
	}

	return loan
}

func ToDomainLoans(models []model.Loan) []domain.Loan {
	loans := make([]domain.Loan, len(models))
	for i := range models {
		loans[i] = *ToDomainLoan(&models[i])
	}
	return loans
}

func ToModelLoan(d *domain.Loan) *model.Loan {
	if d == nil {
		return nil
	}

	return &model.Loan{
		ID:           d.ID,
		BookID:       d.BookID,
		UserID:       d.UserID,
		LoanType:     model.LoanType(d.LoanType),
		StartDate:    d.StartDate,
		DueDate:      d.DueDate,
		ReturnedDate: d.ReturnedDate,
		CreatedAt:    d.CreatedAt,
		UpdatedAt:    d.UpdatedAt,
	}
}

