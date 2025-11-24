package repository

import (
	"errors"
	"library/internal/domain"
	"library/internal/repository/mapper"
	"library/internal/repository/model"

	"gorm.io/gorm"
)

var ErrNotFound = errors.New("record not found")

type BookRepository interface {
	FindAll() ([]domain.Book, error)
	FindByID(id uint) (*domain.Book, error)
	Create(book *domain.Book) (*domain.Book, error)
	Update(book *domain.Book) (*domain.Book, error)
	Delete(id uint) error
}

type bookRepository struct {
	db *gorm.DB
}

func NewBookRepository(db *gorm.DB) BookRepository {
	return &bookRepository{db: db}
}

func (r *bookRepository) FindAll() ([]domain.Book, error) {
	var bookModels []model.Book
	err := r.db.Find(&bookModels).Error
	if err != nil {
		return nil, err
	}

	return mapper.ToDomainBooks(bookModels), nil
}

func (r *bookRepository) FindByID(id uint) (*domain.Book, error) {
	var bookModel model.Book
	err := r.db.First(&bookModel, id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return mapper.ToDomainBook(&bookModel), nil
}

func (r *bookRepository) Create(book *domain.Book) (*domain.Book, error) {
	bookModel := mapper.ToModelBook(book)
	err := r.db.Create(bookModel).Error
	if err != nil {
		return nil, err
	}

	return mapper.ToDomainBook(bookModel), nil
}

func (r *bookRepository) Update(book *domain.Book) (*domain.Book, error) {
	bookModel := mapper.ToModelBook(book)
	err := r.db.Model(&model.Book{}).Where("id = ?", book.ID).Updates(bookModel).Error
	if err != nil {
		return nil, err
	}

	updatedModel := model.Book{}
	err = r.db.First(&updatedModel, book.ID).Error
	if err != nil {
		return nil, err
	}

	return mapper.ToDomainBook(&updatedModel), nil
}

func (r *bookRepository) Delete(id uint) error {
	err := r.db.Delete(&model.Book{}, id).Error
	return err
}
