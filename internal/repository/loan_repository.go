package repository

import (
	"library/internal/domain"
	"library/internal/repository/mapper"
	"library/internal/repository/model"
	"time"

	"gorm.io/gorm"
)

type LoanRepository interface {
	Create(loan *domain.Loan) (*domain.Loan, error)
	FindActiveLoanByBookAndUser(bookID, userID uint) (*domain.Loan, error)
	FindByID(id uint) (*domain.Loan, error)
	FindByUserID(userID uint) ([]domain.Loan, error)
	Update(loan *domain.Loan) (*domain.Loan, error)
	AutoReturnExpiredReservations(now time.Time) error
}

type loanRepository struct {
	db *gorm.DB
}

func NewLoanRepository(db *gorm.DB) LoanRepository {
	return &loanRepository{db: db}
}

func (r *loanRepository) Create(loan *domain.Loan) (*domain.Loan, error) {
	loanModel := mapper.ToModelLoan(loan)
	err := r.db.Create(loanModel).Error
	if err != nil {
		return nil, err
	}

	return mapper.ToDomainLoan(loanModel), nil
}

func (r *loanRepository) FindActiveLoanByBookAndUser(bookID, userID uint) (*domain.Loan, error) {
	now := time.Now()
	err := r.AutoReturnExpiredReservations(now)
	if err != nil {
		return nil, err
	}

	var loanModel model.Loan
	err = r.db.Where("book_id = ?", bookID).
		Where("user_id = ?", userID).
		Where("returned_date IS NULL").
		Where("due_date >= ?", now).
		First(&loanModel).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return mapper.ToDomainLoan(&loanModel), nil
}

func (r *loanRepository) FindByID(id uint) (*domain.Loan, error) {
	var loanModel model.Loan
	err := r.db.First(&loanModel, id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return mapper.ToDomainLoan(&loanModel), nil
}

func (r *loanRepository) FindByUserID(userID uint) ([]domain.Loan, error) {
	var loanModels []model.Loan
	err := r.db.Model(&model.Loan{}).
		Where(&model.Loan{UserID: userID}).
		Order("created_at DESC").
		Find(&loanModels).Error
	if err != nil {
		return nil, err
	}

	return mapper.ToDomainLoans(loanModels), nil
}

func (r *loanRepository) Update(loan *domain.Loan) (*domain.Loan, error) {
	loanModel := mapper.ToModelLoan(loan)
	err := r.db.Model(&model.Loan{}).Where("id = ?", loan.ID).Updates(loanModel).Error
	if err != nil {
		return nil, err
	}

	updatedModel := model.Loan{}
	err = r.db.First(&updatedModel, loan.ID).Error
	if err != nil {
		return nil, err
	}

	return mapper.ToDomainLoan(&updatedModel), nil
}

func (r *loanRepository) AutoReturnExpiredReservations(now time.Time) error {
	result := r.db.Model(&model.Loan{}).
		Where("loan_type = ?", model.LoanTypeReserve).
		Where("returned_date IS NULL").
		Where("due_date < ?", now).
		Update("returned_date", now)

	if result.Error != nil {
		return result.Error
	}
	return nil
}
