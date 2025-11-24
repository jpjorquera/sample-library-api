package service

import (
	"errors"
	"library/internal/domain"
	"testing"
	"time"
)

func TestReserveBook_SuccessfullyCreatesReservation(t *testing.T) {
	// Given: A book with available copies
	bookID := uint(1)
	userID := uint(1)
	book := &domain.Book{ID: bookID, TotalCopies: intPtr(5)}

	bookRepo := newMockBookRepository()
	bookRepo.books[bookID] = book
	bookRepo.activeLoans[bookID] = 2 // 2 active loans, 3 copies available

	loanRepo := newMockLoanRepository()
	service := NewBookService(bookRepo, loanRepo)

	// When: User reserves the book
	loan, err := service.ReserveBook(bookID, userID)

	// Then: Reservation is created successfully
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if loan == nil {
		t.Fatal("expected loan to be created")
	}
	if loan.LoanType != "reserve" {
		t.Errorf("expected loan type to be 'reserve', got %s", loan.LoanType)
	}
	if loan.ReturnedDate != nil {
		t.Error("expected returned date to be nil for new reservation")
	}
}

func TestReserveBook_ReturnsErrorWhenBookNotFound(t *testing.T) {
	// Given: A book that doesn't exist
	bookID := uint(999)
	userID := uint(1)

	bookRepo := newMockBookRepository()
	loanRepo := newMockLoanRepository()
	service := NewBookService(bookRepo, loanRepo)

	// When: User tries to reserve the book
	loan, err := service.ReserveBook(bookID, userID)

	// Then: Error is returned
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
	if loan != nil {
		t.Error("expected loan to be nil")
	}
}

func TestReserveBook_ReturnsErrorWhenBookHasNoInventoryTracking(t *testing.T) {
	// Given: A book without inventory tracking
	bookID := uint(1)
	userID := uint(1)
	book := &domain.Book{ID: bookID, TotalCopies: nil}

	bookRepo := newMockBookRepository()
	bookRepo.books[bookID] = book

	loanRepo := newMockLoanRepository()
	service := NewBookService(bookRepo, loanRepo)

	// When: User tries to reserve the book
	loan, err := service.ReserveBook(bookID, userID)

	// Then: Error is returned
	if !errors.Is(err, ErrNoInventoryTracking) {
		t.Errorf("expected ErrNoInventoryTracking, got %v", err)
	}
	if loan != nil {
		t.Error("expected loan to be nil")
	}
}

func TestReserveBook_ReturnsErrorWhenNoCopiesAvailable(t *testing.T) {
	// Given: A book with all copies borrowed
	bookID := uint(1)
	userID := uint(1)
	book := &domain.Book{ID: bookID, TotalCopies: intPtr(3)}

	bookRepo := newMockBookRepository()
	bookRepo.books[bookID] = book
	bookRepo.activeLoans[bookID] = 3 // All copies are borrowed

	loanRepo := newMockLoanRepository()
	service := NewBookService(bookRepo, loanRepo)

	// When: User tries to reserve the book
	loan, err := service.ReserveBook(bookID, userID)

	// Then: Error is returned
	if err != ErrNoAvailableCopies {
		t.Errorf("expected ErrNoAvailableCopies, got %v", err)
	}
	if loan != nil {
		t.Error("expected loan to be nil")
	}
}

func TestReserveBook_ReturnsErrorWhenUserAlreadyHasActiveLoan(t *testing.T) {
	// Given: User already has an active loan for the book
	bookID := uint(1)
	userID := uint(1)
	book := &domain.Book{ID: bookID, TotalCopies: intPtr(5)}

	existingLoan := &domain.Loan{
		ID:           1,
		BookID:       bookID,
		UserID:       userID,
		LoanType:     "borrow",
		DueDate:      time.Now().Add(24 * time.Hour),
		ReturnedDate: nil,
	}

	bookRepo := newMockBookRepository()
	bookRepo.books[bookID] = book
	bookRepo.activeLoans[bookID] = 1

	loanRepo := newMockLoanRepository()
	loanRepo.loans[1] = existingLoan

	service := NewBookService(bookRepo, loanRepo)

	// When: User tries to reserve the same book
	loan, err := service.ReserveBook(bookID, userID)

	// Then: Error is returned
	if !errors.Is(err, ErrAlreadyHasLoan) {
		t.Errorf("expected ErrAlreadyHasLoan, got %v", err)
	}
	if loan != nil {
		t.Error("expected loan to be nil")
	}
}

func TestReserveBook_ExpiredReservationAutoReturn(t *testing.T) {
	// Given: A book with an expired reservation
	bookID := uint(1)
	userID := uint(1)
	book := &domain.Book{ID: bookID, TotalCopies: intPtr(5)}

	expiredReservation := &domain.Loan{
		ID:           1,
		BookID:       bookID,
		UserID:       userID,
		LoanType:     "reserve",
		StartDate:    time.Now().Add(-2 * time.Hour),
		DueDate:      time.Now().Add(-1 * time.Hour), // Expired 1 hour ago
		ReturnedDate: nil,
		CreatedAt:    time.Now().Add(-2 * time.Hour),
		UpdatedAt:    time.Now().Add(-2 * time.Hour),
	}

	bookRepo := newMockBookRepository()
	bookRepo.books[bookID] = book
	bookRepo.activeLoans[bookID] = 0 // No active loans after auto-return

	loanRepo := newMockLoanRepository()
	loanRepo.loans[1] = expiredReservation

	service := NewBookService(bookRepo, loanRepo)

	// When: User tries to reserve the book
	loan, err := service.ReserveBook(bookID, userID)

	// Then: New reservation is created and expired reservation is auto-returned
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if loan == nil {
		t.Fatal("expected loan to be created")
	}

	// Verify the expired reservation was auto-returned
	expiredLoan := loanRepo.loans[1]
	if expiredLoan.ReturnedDate == nil {
		t.Error("expected expired reservation to be auto-returned")
	}
}

func TestLoanBook_SuccessfullyCreatesNewLoan(t *testing.T) {
	// Given: A book with available copies and no existing loan
	bookID := uint(1)
	userID := uint(1)
	book := &domain.Book{ID: bookID, TotalCopies: intPtr(5)}

	bookRepo := newMockBookRepository()
	bookRepo.books[bookID] = book
	bookRepo.activeLoans[bookID] = 2

	loanRepo := newMockLoanRepository()
	service := NewBookService(bookRepo, loanRepo)

	// When: User borrows the book
	loan, err := service.LoanBook(bookID, userID)

	// Then: Loan is created successfully
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if loan == nil {
		t.Fatal("expected loan to be created")
	}
	if loan.LoanType != "borrow" {
		t.Errorf("expected loan type to be 'borrow', got %s", loan.LoanType)
	}
	if loan.ReturnedDate != nil {
		t.Error("expected returned date to be nil for new loan")
	}
}

func TestLoanBook_ConvertsReservationToLoan(t *testing.T) {
	// Given: User has an active reservation for the book
	bookID := uint(1)
	userID := uint(1)
	book := &domain.Book{ID: bookID, TotalCopies: intPtr(5)}

	existingReservation := &domain.Loan{
		ID:           1,
		BookID:       bookID,
		UserID:       userID,
		LoanType:     "reserve",
		DueDate:      time.Now().Add(30 * time.Minute),
		ReturnedDate: nil,
	}

	bookRepo := newMockBookRepository()
	bookRepo.books[bookID] = book
	bookRepo.activeLoans[bookID] = 1

	loanRepo := newMockLoanRepository()
	loanRepo.loans[1] = existingReservation

	service := NewBookService(bookRepo, loanRepo)

	// When: User borrows the book
	loan, err := service.LoanBook(bookID, userID)

	// Then: Reservation is converted to a loan
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if loan == nil {
		t.Fatal("expected loan to be created")
	}
	if loan.ID != 1 {
		t.Errorf("expected loan to have same ID as reservation (1), got %d", loan.ID)
	}
	if loan.LoanType != "borrow" {
		t.Errorf("expected loan type to be 'borrow', got %s", loan.LoanType)
	}
}

func TestLoanBook_ReturnsErrorWhenUserAlreadyHasActiveLoan(t *testing.T) {
	// Given: User already has an active loan for the book
	bookID := uint(1)
	userID := uint(1)
	book := &domain.Book{ID: bookID, TotalCopies: intPtr(5)}

	existingLoan := &domain.Loan{
		ID:           1,
		BookID:       bookID,
		UserID:       userID,
		LoanType:     "borrow",
		DueDate:      time.Now().Add(24 * time.Hour),
		ReturnedDate: nil,
	}

	bookRepo := newMockBookRepository()
	bookRepo.books[bookID] = book
	bookRepo.activeLoans[bookID] = 1

	loanRepo := newMockLoanRepository()
	loanRepo.loans[1] = existingLoan

	service := NewBookService(bookRepo, loanRepo)

	// When: User tries to borrow the same book again
	loan, err := service.LoanBook(bookID, userID)

	// Then: Error is returned
	if !errors.Is(err, ErrAlreadyHasActiveLoan) {
		t.Errorf("expected ErrAlreadyHasActiveLoan, got %v", err)
	}
	if loan != nil {
		t.Error("expected loan to be nil")
	}
}

func TestLoanBook_ReturnsErrorWhenNoCopiesAvailable(t *testing.T) {
	// Given: A book with all copies borrowed
	bookID := uint(1)
	userID := uint(1)
	book := &domain.Book{ID: bookID, TotalCopies: intPtr(3)}

	bookRepo := newMockBookRepository()
	bookRepo.books[bookID] = book
	bookRepo.activeLoans[bookID] = 3 // All copies are borrowed

	loanRepo := newMockLoanRepository()
	service := NewBookService(bookRepo, loanRepo)

	// When: User tries to borrow the book
	loan, err := service.LoanBook(bookID, userID)

	// Then: Error is returned
	if !errors.Is(err, ErrNoAvailableCopies) {
		t.Errorf("expected ErrNoAvailableCopies, got %v", err)
	}
	if loan != nil {
		t.Error("expected loan to be nil")
	}
}
