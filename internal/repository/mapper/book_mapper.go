package mapper

import (
	"library/internal/domain"
	"library/internal/repository/model"
)

func ToDomainBook(m *model.Book) *domain.Book {
	if m == nil {
		return nil
	}

	book := &domain.Book{
		ID:        m.ID,
		Title:     m.Title,
		Author:    m.Author,
		Cover:     m.Cover,
		ISBN:      m.ISBN,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}

	if m.Inventory != nil {
		totalCopies := m.Inventory.Quantity
		book.TotalCopies = &totalCopies
	}

	return book
}

func ToDomainBooks(models []model.Book) []domain.Book {
	books := make([]domain.Book, len(models))
	for i := range models {
		books[i] = *ToDomainBook(&models[i])
	}
	return books
}

func ToModelBook(d *domain.Book) *model.Book {
	if d == nil {
		return nil
	}

	return &model.Book{
		ID:        d.ID,
		Title:     d.Title,
		Author:    d.Author,
		Cover:     d.Cover,
		ISBN:      d.ISBN,
		CreatedAt: d.CreatedAt,
		UpdatedAt: d.UpdatedAt,
	}
}
