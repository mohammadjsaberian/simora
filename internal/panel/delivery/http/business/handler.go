package business

import (
	businessgrpc "simora/internal/panel/delivery/grpc/client/business"
	usergrpc "simora/internal/panel/delivery/grpc/client/user"
)

type Handler struct {
	businessClient  *businessgrpc.Client
	profileResolver *ProfileResolver
}

func New(businessClient *businessgrpc.Client, userClient *usergrpc.Client) *Handler {
	return &Handler{businessClient: businessClient, profileResolver: NewProfileResolver(businessClient, userClient)}
}
