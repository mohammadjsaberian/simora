package bootstrap

import (
	"simora/pkg/auth"
	"google.golang.org/grpc"

	userclient "simora/internal/panel/delivery/grpc/client/user"
	userhandler "simora/internal/panel/delivery/http/user"
)

type Container struct {
	UserHandler *userhandler.Handler
}

func NewContainer(
	userConn *grpc.ClientConn,
	authService *auth.Service,
) *Container {

	userClient := userclient.New(userConn)

	userHandler := userhandler.New(
		userClient,
		authService,
	)

	return &Container{
		UserHandler: userHandler,
	}
}
