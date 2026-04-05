package auth

import "errors"

var (
	ErrProviderNotFound      = errors.New("provider not found")
	ErrInvalidToken          = errors.New("invalid token")
	ErrTokenExpired          = errors.New("token expired")
	ErrCodeExchange          = errors.New("failed to exchange authorization code")
	ErrUserFetch             = errors.New("failed to fetch user information")
	ErrRepositoryAccessCheck = errors.New("failed to check repository access")
	ErrUnauthorized          = errors.New("unauthorized")
)
