// RepositoryとServiceの間でエラーの意味を共有するためのもの
package domain

import "errors"

var (
	ErrRefreshTokenNotFound             = errors.New("refresh token not found")
	ErrRefreshTokenExpired              = errors.New("refresh token expired")
	ErrRefreshTokenReuse                = errors.New("refresh token reuse detected")
	ErrOAuthRegistrationSessionNotFound = errors.New("OAuth registration session not found")
	ErrOAuthRegistrationSessionExpired  = errors.New("OAuth registration session expired")
	ErrOAuthRegistrationSessionConsumed = errors.New("OAuth registration session already consumed")
	ErrOAuthIdentityAlreadyExists       = errors.New("OAuth identity already exists")
)
