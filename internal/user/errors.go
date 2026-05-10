package user

import (
	"errors"
)

var (
	ErrInvalidInput      = errors.New("invalid input")
	ErrInvalidPassword   = errors.New("invalid password")
	ErrUserNotFound      = errors.New("user not found")
	ErrUserAlreadyExists = errors.New("user already exists")
	ErrHashingFailed     = errors.New("hashing failed")
	ErrAuthFailed        = errors.New("authentication failed")
)
