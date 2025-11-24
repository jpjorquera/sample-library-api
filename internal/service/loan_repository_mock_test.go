package service

import (
	"library/internal/domain"
	"library/internal/repository"
	"time"
)

type mockLoanRepository struct {
	loans map[uint]*domain.Loan
	err   error
}

func newMockLoanRepository() *mockLoanRepository {
	return &mockLoanRepository{
		loans: make(map[uint]*domain.Loan),
	}
}

func (m *mockLoanRepository) Create(loan *domain.Loan) (*domain.Loan, error) {
	if m.err != nil {
		return nil, m.err
	}
	loan.ID = uint(len(m.loans) + 1)
	m.loans[loan.ID] = loan
	return loan, nil
}

func (m *mockLoanRepository) FindActiveLoanByBookAndUser(bookID, userID uint) (*domain.Loan, error) {
	// Auto-return expired reservations first (mimicking real behavior)
	now := time.Now()
	_ = m.AutoReturnExpiredReservations(now)

	if m.err != nil {
		return nil, m.err
	}
	for _, loan := range m.loans {
		if loan.BookID == bookID && loan.UserID == userID && loan.ReturnedDate == nil {
			// Skip expired loans
			if loan.DueDate.Before(now) {
				continue
			}
			return loan, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (m *mockLoanRepository) FindByID(id uint) (*domain.Loan, error) {
	if m.err != nil {
		return nil, m.err
	}
	loan, exists := m.loans[id]
	if !exists {
		return nil, repository.ErrNotFound
	}
	return loan, nil
}

func (m *mockLoanRepository) FindByUserID(userID uint) ([]domain.Loan, error) {
	if m.err != nil {
		return nil, m.err
	}
	loans := make([]domain.Loan, 0)
	for _, loan := range m.loans {
		if loan.UserID == userID {
			loans = append(loans, *loan)
		}
	}
	return loans, nil
}

func (m *mockLoanRepository) Update(loan *domain.Loan) (*domain.Loan, error) {
	if m.err != nil {
		return nil, m.err
	}
	if _, exists := m.loans[loan.ID]; !exists {
		return nil, repository.ErrNotFound
	}
	m.loans[loan.ID] = loan
	return loan, nil
}

func (m *mockLoanRepository) AutoReturnExpiredReservations(now time.Time) error {
	if m.err != nil {
		return m.err
	}
	for _, loan := range m.loans {
		if loan.LoanType == "reserve" && loan.ReturnedDate == nil && loan.DueDate.Before(now) {
			loan.ReturnedDate = &now
		}
	}
	return nil
}
