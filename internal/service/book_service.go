package service

import (
	"library/internal/domain"
	"library/internal/repository"
)

type BookService interface {
	GetAllBooks() ([]domain.Book, error)
	CreateBook(book *domain.Book) (*domain.Book, error)
	UpdateBook(book *domain.Book) (*domain.Book, error)
	DeleteBook(id uint) error
}

type bookService struct {
	bookRepo repository.BookRepository
}

func NewBookService(bookRepo repository.BookRepository) BookService {
	return &bookService{bookRepo: bookRepo}
}

func (s *bookService) GetAllBooks() ([]domain.Book, error) {
	books, err := s.bookRepo.FindAll()
	if err != nil {
		return nil, ErrDatabase
	}
	return books, nil
}

func (s *bookService) CreateBook(book *domain.Book) (*domain.Book, error) {
	createdBook, err := s.bookRepo.Create(book)
	if err != nil {
		return nil, ErrDatabase
	}
	return createdBook, nil
}

func (s *bookService) UpdateBook(book *domain.Book) (*domain.Book, error) {
	// Check if book exists
	_, err := s.bookRepo.FindByID(book.ID)
	if err != nil {
		if err == repository.ErrNotFound {
			return nil, ErrNotFound
		}
		return nil, ErrDatabase
	}

	updatedBook, err := s.bookRepo.Update(book)
	if err != nil {
		return nil, ErrDatabase
	}
	return updatedBook, nil
}

func (s *bookService) DeleteBook(id uint) error {
	// Check if book exists
	_, err := s.bookRepo.FindByID(id)
	if err != nil {
		if err == repository.ErrNotFound {
			return ErrNotFound
		}
		return ErrDatabase
	}

	err = s.bookRepo.Delete(id)
	if err != nil {
		return ErrDatabase
	}
	return nil
}
