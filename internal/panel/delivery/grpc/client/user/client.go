package user

import (
	apikeyv1 "simora/contract/proto/user/v1/apikey"
	getmev1 "simora/contract/proto/user/v1/getme"
	loginv1 "simora/contract/proto/user/v1/login"
	refreshv1 "simora/contract/proto/user/v1/refresh"
	registerv1 "simora/contract/proto/user/v1/register"

	"google.golang.org/grpc"
)

type Client struct {
	registerClient registerv1.RegisterServiceClient

	loginClient loginv1.LoginServiceClient

	getMeClient getmev1.GetMeServiceClient

	refreshClient refreshv1.RefreshServiceClient

	apiKeyClient apikeyv1.APIKeyServiceClient
}

func New(
	conn *grpc.ClientConn,
) *Client {

	return &Client{

		registerClient: registerv1.NewRegisterServiceClient(
			conn,
		),

		loginClient: loginv1.NewLoginServiceClient(
			conn,
		),

		getMeClient: getmev1.NewGetMeServiceClient(
			conn,
		),

		refreshClient: refreshv1.NewRefreshServiceClient(
			conn,
		),

		apiKeyClient: apikeyv1.NewAPIKeyServiceClient(
			conn,
		),
	}
}
