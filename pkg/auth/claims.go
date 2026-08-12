package auth

import (
	jwtv5 "github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UserID   uint64    `json:"user_id"`
	TenantID uint64    `json:"tenant_id"`
	RoleID   uint64    `json:"role_id"`
	RoleName string    `json:"role_name"`
	Type     TokenType `json:"type"`

	jwtv5.RegisteredClaims
}
