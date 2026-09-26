package bootstrap

import (
	"google.golang.org/grpc"
	"simora/pkg/auth"

	businessclient "simora/internal/panel/delivery/grpc/client/business"
	userclient "simora/internal/panel/delivery/grpc/client/user"
	businesshandler "simora/internal/panel/delivery/http/business"
	categoryhandler "simora/internal/panel/delivery/http/category"
	producthandler "simora/internal/panel/delivery/http/product"
	userhandler "simora/internal/panel/delivery/http/user"
)

type Container struct {
	UserHandler     *userhandler.Handler
	ProductHandler  *producthandler.Handler
	CategoryHandler *categoryhandler.Handler
	BusinessHandler *businesshandler.Handler
}

func NewContainer(
	userConn *grpc.ClientConn,
	businessConn *grpc.ClientConn,
	authService *auth.Service,
) *Container {

	userClient := userclient.New(userConn)

	userHandler := userhandler.New(
		userClient,
		authService,
	)
	businessClient := businessclient.New(businessConn)
	productHandler := producthandler.New(businessClient)
	categoryHandler := categoryhandler.New(businessClient)
	businessHandler := businesshandler.New(businessClient, userClient)

	return &Container{
		UserHandler:     userHandler,
		ProductHandler:  productHandler,
		CategoryHandler: categoryHandler,
		BusinessHandler: businessHandler,
	}
}
