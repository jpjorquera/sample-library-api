package service

import (
	"library/internal/domain"
	"library/internal/repository"
	"time"
)

type BookService interface {
	GetAllBooks() ([]domain.Book, error)
	CreateBook(book *domain.Book) (*domain.Book, error)
	UpdateBook(book *domain.Book) (*domain.Book, error)
	DeleteBook(id uint) error
	ReserveBook(bookID, userID uint) (*domain.Loan, error)
	LoanBook(bookID, userID uint) (*domain.Loan, error)
}

type bookService struct {
	bookRepo repository.BookRepository
	loanRepo repository.LoanRepository
}

func NewBookService(bookRepo repository.BookRepository, loanRepo repository.LoanRepository) BookService {
	return &bookService{
		bookRepo: bookRepo,
		loanRepo: loanRepo,
	}
}

func (s *bookService) GetAllBooks() ([]domain.Book, error) {
	books, err := s.bookRepo.FindAll()
	if err != nil {
		return nil, ErrDatabase
	}

	for i := range books {
		activeLoans, err := s.bookRepo.CountActiveLoans(books[i].ID)
		if err != nil {
			return nil, ErrDatabase
		}
		books[i].AvailableCopies = calculateAvailableCopies(books[i].TotalCopies, activeLoans)
	}

	return books, nil
}

func (s *bookService) CreateBook(book *domain.Book) (*domain.Book, error) {
	createdBook, err := s.bookRepo.Create(book)
	if err != nil {
		return nil, ErrDatabase
	}

	activeLoans, err := s.bookRepo.CountActiveLoans(createdBook.ID)
	if err != nil {
		return nil, ErrDatabase
	}
	createdBook.AvailableCopies = calculateAvailableCopies(createdBook.TotalCopies, activeLoans)

	return createdBook, nil
}

func (s *bookService) UpdateBook(book *domain.Book) (*domain.Book, error) {
	_, err := s.bookRepo.FindByID(book.ID)
	if err != nil {
		if err == repository.ErrNotFound {
			return nil, ErrNotFound
		}
		return nil, ErrDatabase
	}

	if book.TotalCopies != nil {
		activeLoans, err := s.bookRepo.CountActiveLoans(book.ID)
		if err != nil {
			return nil, ErrDatabase
		}

		if *book.TotalCopies < activeLoans {
			return nil, ErrCannotReduceInventory
		}
	}

	updatedBook, err := s.bookRepo.Update(book)
	if err != nil {
		return nil, ErrDatabase
	}

	activeLoans, err := s.bookRepo.CountActiveLoans(updatedBook.ID)
	if err != nil {
		return nil, ErrDatabase
	}
	updatedBook.AvailableCopies = calculateAvailableCopies(updatedBook.TotalCopies, activeLoans)

	return updatedBook, nil
}

func (s *bookService) DeleteBook(id uint) error {
	_, err := s.bookRepo.FindByID(id)
	if err != nil {
		if err == repository.ErrNotFound {
			return ErrNotFound
		}
		return ErrDatabase
	}

	activeLoans, err := s.bookRepo.CountActiveLoans(id)
	if err != nil {
		return ErrDatabase
	}

	if activeLoans > 0 {
		return ErrCannotDeleteBook
	}

	err = s.bookRepo.Delete(id)
	if err != nil {
		return ErrDatabase
	}
	return nil
}

func (s *bookService) ReserveBook(bookID, userID uint) (*domain.Loan, error) {
	book, err := validateBookExists(s.bookRepo, bookID)
	if err != nil {
		return nil, err
	}

	if err := validateBookHasInventory(book); err != nil {
		return nil, err
	}

	activeLoans, err := s.bookRepo.CountActiveLoans(bookID)
	if err != nil {
		return nil, ErrDatabase
	}
	if err := validateBookHasAvailableCopies(book, activeLoans); err != nil {
		return nil, err
	}

	_, err = checkExistingLoan(s.loanRepo, bookID, userID)
	if err == nil {
		return nil, ErrAlreadyHasLoan
	}
	if err != repository.ErrNotFound {
		return nil, err
	}

	// Create reservation (1 hour duration)
	now := time.Now()
	loan := &domain.Loan{
		BookID:    bookID,
		UserID:    userID,
		LoanType:  "reserve",
		StartDate: now,
		DueDate:   now.Add(1 * time.Hour),
		CreatedAt: now,
		UpdatedAt: now,
	}

	createdLoan, err := s.loanRepo.Create(loan)
	if err != nil {
		return nil, ErrDatabase
	}

	return createdLoan, nil
}

func (s *bookService) LoanBook(bookID, userID uint) (*domain.Loan, error) {
	book, err := validateBookExists(s.bookRepo, bookID)
	if err != nil {
		return nil, err
	}

	if err := validateBookHasInventory(book); err != nil {
		return nil, err
	}

	activeLoans, err := s.bookRepo.CountActiveLoans(bookID)
	if err != nil {
		return nil, ErrDatabase
	}
	if err := validateBookHasAvailableCopies(book, activeLoans); err != nil {
		return nil, err
	}

	existingLoan, err := checkExistingLoan(s.loanRepo, bookID, userID)
	if err == nil {
		// If it's a reservation, convert it to a loan
		if existingLoan.LoanType == "reserve" {
			now := time.Now()
			existingLoan.LoanType = "borrow"
			existingLoan.StartDate = now
			existingLoan.DueDate = now.Add(2 * 24 * time.Hour)
			existingLoan.UpdatedAt = now
			updatedLoan, err := s.loanRepo.Update(existingLoan)
			if err != nil {
				return nil, ErrDatabase
			}
			return updatedLoan, nil
		}
		return nil, ErrAlreadyHasActiveLoan
	}
	if err != repository.ErrNotFound {
		return nil, err
	}

	// Create new loan (2 days duration)
	now := time.Now()
	loan := &domain.Loan{
		BookID:    bookID,
		UserID:    userID,
		LoanType:  "borrow",
		StartDate: now,
		DueDate:   now.Add(2 * 24 * time.Hour),
		CreatedAt: now,
		UpdatedAt: now,
	}

	createdLoan, err := s.loanRepo.Create(loan)
	if err != nil {
		return nil, ErrDatabase
	}

	return createdLoan, nil
}
