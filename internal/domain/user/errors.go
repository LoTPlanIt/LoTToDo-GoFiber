package user

import "errors"

var (
	ErrNotFound        = errors.New("user not found")
	ErrInvalidUsername = errors.New("invalid username")
	ErrInvalidEmail    = errors.New("invalid email")
	ErrEmailTaken      = errors.New("email already exists")
)
