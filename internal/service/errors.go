package service

import "errors"

var (
	ErrNotFound              = errors.New("record not found")
	ErrExternalAPI           = errors.New("failed to connect to upstream service")
	ErrDatabase              = errors.New("database failure")
	ErrForbidden             = errors.New("forbidden")
	ErrNoAvailableCopies     = errors.New("no available copies")
	ErrAlreadyHasLoan        = errors.New("user already has an active loan or reservation for this book")
	ErrAlreadyHasActiveLoan  = errors.New("user already has an active loan for this book")
	ErrNoInventoryTracking   = errors.New("book does not have inventory tracking")
	ErrAlreadyReturned       = errors.New("loan already returned")
	ErrOnlyBorrowedCanBeLent = errors.New("only borrowed books can be lent")
	ErrCannotLendToSelf      = errors.New("cannot lend book to yourself")
)
