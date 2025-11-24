package service

import (
	"errors"
	"library/internal/domain"
	"testing"
	"time"
)

func TestReturnLoan_SuccessfullyReturnsLoan(t *testing.T) {
	// Given: User has an active loan
	loanID := uint(1)
	userID := uint(1)
	loan := &domain.Loan{
		ID:           loanID,
		UserID:       userID,
		ReturnedDate: nil,
	}

	loanRepo := newMockLoanRepository()
	loanRepo.loans[loanID] = loan

	service := NewLoanService(loanRepo)

	// When: User returns the loan
	returnedLoan, err := service.ReturnLoan(loanID, userID)

	// Then: Loan is marked as returned
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if returnedLoan == nil {
		t.Fatal("expected loan to be returned")
	}
	if returnedLoan.ReturnedDate == nil {
		t.Error("expected returned date to be set")
	}
}

func TestReturnLoan_ReturnsErrorWhenLoanNotFound(t *testing.T) {
	// Given: A loan that doesn't exist
	loanID := uint(999)
	userID := uint(1)

	loanRepo := newMockLoanRepository()
	service := NewLoanService(loanRepo)

	// When: User tries to return the loan
	loan, err := service.ReturnLoan(loanID, userID)

	// Then: Error is returned
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
	if loan != nil {
		t.Error("expected loan to be nil")
	}
}

func TestReturnLoan_ReturnsErrorWhenWrongUser(t *testing.T) {
	// Given: A loan belonging to a different user
	loanID := uint(1)
	ownerUserID := uint(1)
	differentUserID := uint(2)

	loan := &domain.Loan{
		ID:           loanID,
		UserID:       ownerUserID,
		ReturnedDate: nil,
	}

	loanRepo := newMockLoanRepository()
	loanRepo.loans[loanID] = loan

	service := NewLoanService(loanRepo)

	// When: Different user tries to return the loan
	returnedLoan, err := service.ReturnLoan(loanID, differentUserID)

	// Then: Error is returned
	if !errors.Is(err, ErrForbidden) {
		t.Errorf("expected ErrForbidden, got %v", err)
	}
	if returnedLoan != nil {
		t.Error("expected loan to be nil")
	}
}

func TestReturnLoan_ReturnsErrorWhenAlreadyReturned(t *testing.T) {
	// Given: A loan that was already returned
	loanID := uint(1)
	userID := uint(1)
	returnedTime := time.Now().Add(-1 * time.Hour)

	loan := &domain.Loan{
		ID:           loanID,
		UserID:       userID,
		ReturnedDate: timePtr(returnedTime),
	}

	loanRepo := newMockLoanRepository()
	loanRepo.loans[loanID] = loan

	service := NewLoanService(loanRepo)

	// When: User tries to return the loan again
	returnedLoan, err := service.ReturnLoan(loanID, userID)

	// Then: Error is returned
	if !errors.Is(err, ErrAlreadyReturned) {
		t.Errorf("expected ErrAlreadyReturned, got %v", err)
	}
	if returnedLoan != nil {
		t.Error("expected loan to be nil")
	}
}

func TestLendLoan_SuccessfullyTransfersLoanToAnotherUser(t *testing.T) {
	// Given: User has a borrowed book
	loanID := uint(1)
	fromUserID := uint(1)
	toUserID := uint(2)

	loan := &domain.Loan{
		ID:           loanID,
		UserID:       fromUserID,
		LoanType:     "borrow",
		ReturnedDate: nil,
	}

	loanRepo := newMockLoanRepository()
	loanRepo.loans[loanID] = loan

	service := NewLoanService(loanRepo)

	// When: User lends the book to another user
	lentLoan, err := service.LendLoan(loanID, fromUserID, toUserID)

	// Then: Loan is transferred to the new user
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if lentLoan == nil {
		t.Fatal("expected loan to be returned")
	}
	if lentLoan.UserID != toUserID {
		t.Errorf("expected loan to be transferred to user %d, got %d", toUserID, lentLoan.UserID)
	}
	if lentLoan.ReturnedDate != nil {
		t.Error("expected returned date to remain nil")
	}
}

func TestLendLoan_ReturnsErrorWhenLoanNotFound(t *testing.T) {
	// Given: A loan that doesn't exist
	loanID := uint(999)
	fromUserID := uint(1)
	toUserID := uint(2)

	loanRepo := newMockLoanRepository()
	service := NewLoanService(loanRepo)

	// When: User tries to lend the loan
	loan, err := service.LendLoan(loanID, fromUserID, toUserID)

	// Then: Error is returned
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
	if loan != nil {
		t.Error("expected loan to be nil")
	}
}

func TestLendLoan_ReturnsErrorWhenWrongFromUser(t *testing.T) {
	// Given: A loan belonging to a different user
	loanID := uint(1)
	ownerUserID := uint(1)
	wrongUserID := uint(2)
	toUserID := uint(3)

	loan := &domain.Loan{
		ID:           loanID,
		UserID:       ownerUserID,
		LoanType:     "borrow",
		ReturnedDate: nil,
	}

	loanRepo := newMockLoanRepository()
	loanRepo.loans[loanID] = loan

	service := NewLoanService(loanRepo)

	// When: Wrong user tries to lend the loan
	lentLoan, err := service.LendLoan(loanID, wrongUserID, toUserID)

	// Then: Error is returned
	if !errors.Is(err, ErrForbidden) {
		t.Errorf("expected ErrForbidden, got %v", err)
	}
	if lentLoan != nil {
		t.Error("expected loan to be nil")
	}
}

func TestLendLoan_ReturnsErrorWhenAlreadyReturned(t *testing.T) {
	// Given: A loan that was already returned
	loanID := uint(1)
	fromUserID := uint(1)
	toUserID := uint(2)

	loan := &domain.Loan{
		ID:           loanID,
		UserID:       fromUserID,
		LoanType:     "borrow",
		ReturnedDate: timePtr(time.Now()),
	}

	loanRepo := newMockLoanRepository()
	loanRepo.loans[loanID] = loan

	service := NewLoanService(loanRepo)

	// When: User tries to lend the returned loan
	lentLoan, err := service.LendLoan(loanID, fromUserID, toUserID)

	// Then: Error is returned
	if !errors.Is(err, ErrAlreadyReturned) {
		t.Errorf("expected ErrAlreadyReturned, got %v", err)
	}
	if lentLoan != nil {
		t.Error("expected loan to be nil")
	}
}

func TestLendLoan_ReturnsErrorWhenTryingToLendReservation(t *testing.T) {
	// Given: User has a reservation (not a borrowed book)
	loanID := uint(1)
	fromUserID := uint(1)
	toUserID := uint(2)

	loan := &domain.Loan{
		ID:           loanID,
		UserID:       fromUserID,
		LoanType:     "reserve",
		ReturnedDate: nil,
	}

	loanRepo := newMockLoanRepository()
	loanRepo.loans[loanID] = loan

	service := NewLoanService(loanRepo)

	// When: User tries to lend the reservation
	lentLoan, err := service.LendLoan(loanID, fromUserID, toUserID)

	// Then: Error is returned
	if !errors.Is(err, ErrOnlyBorrowedCanBeLent) {
		t.Errorf("expected ErrOnlyBorrowedCanBeLent, got %v", err)
	}
	if lentLoan != nil {
		t.Error("expected loan to be nil")
	}
}

func TestLendLoan_ReturnsErrorWhenTryingToLendToSelf(t *testing.T) {
	// Given: User has a borrowed book
	loanID := uint(1)
	userID := uint(1)

	loan := &domain.Loan{
		ID:           loanID,
		UserID:       userID,
		LoanType:     "borrow",
		ReturnedDate: nil,
	}

	loanRepo := newMockLoanRepository()
	loanRepo.loans[loanID] = loan

	service := NewLoanService(loanRepo)

	// When: User tries to lend the book to themselves
	lentLoan, err := service.LendLoan(loanID, userID, userID)

	// Then: Error is returned
	if !errors.Is(err, ErrCannotLendToSelf) {
		t.Errorf("expected ErrCannotLendToSelf, got %v", err)
	}
	if lentLoan != nil {
		t.Error("expected loan to be nil")
	}
}
