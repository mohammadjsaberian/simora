package refresh

import (
	"simora/internal/user/service/user"
	"simora/pkg/auth"
)

type Service struct {
	userService *user.Service
	authService *auth.Service
}

func New(
	userService *user.Service,
	authService *auth.Service,
) *Service {

	return &Service{
		userService: userService,
		authService: authService,
	}
}
