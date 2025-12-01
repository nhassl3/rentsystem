package storage

import "errors"

var (
	ErrCarNotFound       = errors.New("car not found")
	ErrCarNotInStock     = errors.New("car not in stock")
	ErrCarAlreadyExists  = errors.New("car already exists")
	ErrInvalidIdentifier = errors.New("invalid identifier")
)
