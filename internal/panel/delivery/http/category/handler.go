package category

import businessgrpc "simora/internal/panel/delivery/grpc/client/business"

type Handler struct {
	businessClient *businessgrpc.Client
}

func New(businessClient *businessgrpc.Client) *Handler {
	return &Handler{businessClient: businessClient}
}
