package bootstrap

import (
	usergrpc "simora/internal/panel/delivery/grpc/client/user"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func newUserGRPC(
	address string,
	serviceAPIKey string,
) (*grpc.ClientConn, error) {

	return grpc.NewClient(
		address,

		grpc.WithTransportCredentials(
			insecure.NewCredentials(),
		),

		grpc.WithChainUnaryInterceptor(
			usergrpc.ServiceAuthUnaryClientInterceptor(serviceAPIKey),
			usergrpc.AuthUnaryClientInterceptor(),
		),
	)
}

func newBusinessGRPC(address string, serviceAPIKey string) (*grpc.ClientConn, error) {
	return grpc.NewClient(
		address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithChainUnaryInterceptor(
			usergrpc.ServiceAuthUnaryClientInterceptor(serviceAPIKey),
			usergrpc.AuthUnaryClientInterceptor(),
		),
	)
}
