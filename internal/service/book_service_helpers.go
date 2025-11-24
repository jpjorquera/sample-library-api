package service

import (
	"library/internal/domain"
	"library/internal/repository"
)

func calculateAvailableCopies(totalCopies *int, activeLoans int) *int {
	if totalCopies == nil {
		return nil
	}

	availableCopies := *totalCopies - activeLoans
	if availableCopies < 0 {
		availableCopies = 0
	}
	return &availableCopies
}

func validateBookExists(bookRepo repository.BookRepository, bookID uint) (*domain.Book, error) {
	book, err := bookRepo.FindByID(bookID)
	if err != nil {
		if err == repository.ErrNotFound {
			return nil, ErrNotFound
		}
		return nil, ErrDatabase
	}
	return book, nil
}

func validateBookHasInventory(book *domain.Book) error {
	if book.TotalCopies == nil {
		return ErrNoInventoryTracking
	}
	return nil
}

func validateBookHasAvailableCopies(book *domain.Book, activeLoans int) error {
	if book.TotalCopies == nil {
		return ErrNoInventoryTracking
	}

	availableCopies := *book.TotalCopies - activeLoans
	if availableCopies <= 0 {
		return ErrNoAvailableCopies
	}

	return nil
}

func checkExistingLoan(loanRepo repository.LoanRepository, bookID, userID uint) (*domain.Loan, error) {
	existingLoan, err := loanRepo.FindActiveLoanByBookAndUser(bookID, userID)
	if err != nil {
		if err == repository.ErrNotFound {
			return nil, repository.ErrNotFound
		}
		return nil, ErrDatabase
	}
	return existingLoan, nil
}
