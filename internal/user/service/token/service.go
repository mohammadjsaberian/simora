package token

import (
	"simora/internal/user/entity"
	"simora/pkg/auth"
	"time"
)

type Service interface {
	GeneratePair(user entity.User) (auth.Pair, error)

	GenerateAccessToken(user entity.User) (string, error)

	GenerateRefreshToken(user entity.User) (string, error)

	Parse(token string) (*auth.Claims, error)
}

type service struct {
	jwt *auth.Service
}

func New(
	secret string,
	accessTTL time.Duration,
	refreshTTL time.Duration,
) Service {

	return &service{
		jwt: auth.New(
			secret,
			accessTTL,
			refreshTTL,
		),
	}
}

func (s *service) GenerateAccessToken(
	user entity.User,
) (string, error) {

	return s.jwt.GenerateAccessToken(
		user.ID,
		user.TenantID,
		user.RoleID,
	)
}

func (s *service) GenerateRefreshToken(
	user entity.User,
) (string, error) {

	return s.jwt.GenerateRefreshToken(
		user.ID,
		user.TenantID,
		user.RoleID,
	)
}

func (s *service) GeneratePair(
	user entity.User,
) (auth.Pair, error) {

	return s.jwt.GeneratePair(
		user.ID,
		user.TenantID,
		user.RoleID,
	)
}

func (s *service) Parse(
	token string,
) (*auth.Claims, error) {

	return s.jwt.Parse(token)
}
