package domain

import "errors"

var (
	ErrUsernameAlreadyExists = errors.New("username already exists")
	ErrUserNotFound          = errors.New("user not found")

	ErrPostNotFound        = errors.New("post not found")
	ErrImageKeyAlreadyUsed = errors.New("image is already used by another post")

	ErrCannotFollowSelf = errors.New("cannot follow yourself")
)
