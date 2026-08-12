package auth

import (
	"errors"
	"strings"
)

var (
	ErrAuthorizationHeaderRequired = errors.New(
		"authorization header is required",
	)
	ErrInvalidAuthorizationHeader = errors.New(
		"invalid authorization header",
	)
)

func ExtractBearerToken(value string) (string, error) {
	parts := strings.Fields(value)

	if len(parts) == 0 {
		return "", ErrAuthorizationHeaderRequired
	}

	if len(parts) != 2 ||
		!strings.EqualFold(parts[0], "Bearer") ||
		parts[1] == "" {
		return "", ErrInvalidAuthorizationHeader
	}

	return parts[1], nil
}
