package service

import (
	"errors"

	"skyshare/internal/domain"
)

var (
	ErrInvalidInput          = errors.New("invalid user input")
	ErrUsernameAlreadyExists = domain.ErrUsernameAlreadyExists
	ErrUserNotFound          = domain.ErrUserNotFound
)
