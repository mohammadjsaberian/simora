package auth

import (
	"time"

	jwt "github.com/golang-jwt/jwt/v5"
)

func (s *Service) GenerateAccessToken(
	userID uint64,
	tenantID uint64,
	roleID uint64,
) (string, error) {

	now := time.Now()

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		Claims{
			UserID:   userID,
			TenantID: tenantID,
			RoleID:   roleID,

			Type: AccessToken,

			RegisteredClaims: jwt.RegisteredClaims{
				IssuedAt: jwt.NewNumericDate(now),
				ExpiresAt: jwt.NewNumericDate(
					now.Add(s.accessTTL),
				),
			},
		},
	)

	return token.SignedString(
		[]byte(s.secret),
	)
}

func (s *Service) GenerateRefreshToken(
	userID uint64,
	tenantID uint64,
	roleID uint64,
) (string, error) {

	now := time.Now()

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		Claims{
			UserID:   userID,
			TenantID: tenantID,
			RoleID:   roleID,

			Type: RefreshToken,

			RegisteredClaims: jwt.RegisteredClaims{
				IssuedAt: jwt.NewNumericDate(now),
				ExpiresAt: jwt.NewNumericDate(
					now.Add(s.refreshTTL),
				),
			},
		},
	)

	return token.SignedString(
		[]byte(s.secret),
	)
}

func (s *Service) GeneratePair(
	userID uint64,
	tenantID uint64,
	roleID uint64,
) (Pair, error) {

	access, err := s.GenerateAccessToken(
		userID,
		tenantID,
		roleID,
	)

	if err != nil {
		return Pair{}, err
	}

	refresh, err := s.GenerateRefreshToken(
		userID,
		tenantID,
		roleID,
	)

	if err != nil {
		return Pair{}, err
	}

	return Pair{
		AccessToken:  access,
		RefreshToken: refresh,
	}, nil
}
