package user

import (
	usergrpc "simora/internal/panel/delivery/grpc/client/user"
	"simora/pkg/auth"
)

type Handler struct {
	userClient *usergrpc.Client
	auth       *auth.Service
}

func New(
	userClient *usergrpc.Client,
	authService *auth.Service,
) *Handler {

	return &Handler{
		userClient: userClient,
		auth:       authService,
	}
}
