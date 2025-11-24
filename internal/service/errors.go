package service

import "errors"

var (
	ErrNotFound              = errors.New("record not found")
	ErrDatabase              = errors.New("database failure")
	ErrForbidden             = errors.New("forbidden")
	ErrNoAvailableCopies     = errors.New("no available copies")
	ErrAlreadyHasLoan        = errors.New("user already has an active loan or reservation for this book")
	ErrAlreadyHasActiveLoan  = errors.New("user already has an active loan for this book")
	ErrNoInventoryTracking   = errors.New("book does not have inventory tracking")
	ErrAlreadyReturned       = errors.New("loan already returned")
	ErrOnlyBorrowedCanBeLent = errors.New("only borrowed books can be lent")
	ErrCannotLendToSelf      = errors.New("cannot lend book to yourself")
	ErrCannotReduceInventory = errors.New("cannot reduce inventory below the number of borrowed or reserved books")
	ErrCannotDeleteBook      = errors.New("cannot delete book that is currently borrowed or reserved")
)
