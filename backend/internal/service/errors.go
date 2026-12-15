package service

import (
	"errors"

	"skyshare/internal/domain"
)

var (
	ErrInvalidInput          = errors.New("invalid user input")
	ErrUsernameAlreadyExists = domain.ErrUsernameAlreadyExists
	ErrUserNotFound          = domain.ErrUserNotFound

	ErrPostNotFound        = domain.ErrPostNotFound
	ErrImageKeyAlreadyUsed = domain.ErrImageKeyAlreadyUsed
	ErrForbidden           = errors.New("forbidden")
	ErrImageNotUploaded    = errors.New("image has not been uploaded")

	ErrCannotFollowSelf = domain.ErrCannotFollowSelf
)
