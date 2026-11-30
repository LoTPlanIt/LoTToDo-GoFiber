package user

import "errors"

var (
	ErrNotFound     = errors.New("user not found")
	ErrInvalidName  = errors.New("invalid name")
	ErrInvalidEmail = errors.New("invalid email")
	ErrEmailTaken   = errors.New("email already exists")
)
