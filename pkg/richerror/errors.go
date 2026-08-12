package richerror

import "errors"

var (
	ErrInvalidRefreshToken = errors.New("invalid refresh token")

	ErrUserNotFound = errors.New("user not found")

	ErrUserInactive = errors.New("user is inactive")

	ErrInvalidCredentials = errors.New("invalid credentials")
)
