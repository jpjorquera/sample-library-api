package service

import (
	"library/internal/domain"
	"library/internal/repository"
)

type mockBookRepository struct {
	books       map[uint]*domain.Book
	activeLoans map[uint]int
	err         error
}

func newMockBookRepository() *mockBookRepository {
	return &mockBookRepository{
		books:       make(map[uint]*domain.Book),
		activeLoans: make(map[uint]int),
	}
}

func (m *mockBookRepository) FindAll() ([]domain.Book, error) {
	if m.err != nil {
		return nil, m.err
	}
	books := make([]domain.Book, 0, len(m.books))
	for _, book := range m.books {
		books = append(books, *book)
	}
	return books, nil
}

func (m *mockBookRepository) FindByID(id uint) (*domain.Book, error) {
	if m.err != nil {
		return nil, m.err
	}
	book, exists := m.books[id]
	if !exists {
		return nil, repository.ErrNotFound
	}
	return book, nil
}

func (m *mockBookRepository) Create(book *domain.Book) (*domain.Book, error) {
	if m.err != nil {
		return nil, m.err
	}
	book.ID = uint(len(m.books) + 1)
	m.books[book.ID] = book
	return book, nil
}

func (m *mockBookRepository) Update(book *domain.Book) (*domain.Book, error) {
	if m.err != nil {
		return nil, m.err
	}
	if _, exists := m.books[book.ID]; !exists {
		return nil, repository.ErrNotFound
	}
	m.books[book.ID] = book
	return book, nil
}

func (m *mockBookRepository) Delete(id uint) error {
	if m.err != nil {
		return m.err
	}
	if _, exists := m.books[id]; !exists {
		return repository.ErrNotFound
	}
	delete(m.books, id)
	return nil
}

func (m *mockBookRepository) CountActiveLoans(bookID uint) (int, error) {
	if m.err != nil {
		return 0, m.err
	}
	return m.activeLoans[bookID], nil
}
