package service

import (
	"library/internal/domain"
	"library/internal/repository"
)

type LoanService interface {
	GetUserLoans(userID uint) ([]domain.Loan, error)
}

type loanService struct {
	loanRepo repository.LoanRepository
}

func NewLoanService(loanRepo repository.LoanRepository) LoanService {
	return &loanService{loanRepo: loanRepo}
}

func (s *loanService) GetUserLoans(userID uint) ([]domain.Loan, error) {
	loans, err := s.loanRepo.FindByUserID(userID)
	if err != nil {
		return nil, ErrDatabase
	}

	return loans, nil
}
