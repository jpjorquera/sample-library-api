package service

import (
	"library/internal/domain"
	"library/internal/repository"
	"time"
)

type LoanService interface {
	GetUserLoans(userID uint) ([]domain.Loan, error)
	ReturnLoan(loanID, userID uint) (*domain.Loan, error)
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

func (s *loanService) ReturnLoan(loanID, userID uint) (*domain.Loan, error) {
	loan, err := s.loanRepo.FindByID(loanID)
	if err != nil {
		if err == repository.ErrNotFound {
			return nil, ErrNotFound
		}
		return nil, ErrDatabase
	}

	if loan.UserID != userID {
		return nil, ErrForbidden
	}

	if loan.ReturnedDate != nil {
		return nil, ErrAlreadyReturned
	}

	now := time.Now()
	loan.ReturnedDate = &now
	loan.UpdatedAt = now

	updatedLoan, err := s.loanRepo.Update(loan)
	if err != nil {
		return nil, ErrDatabase
	}

	return updatedLoan, nil
}
