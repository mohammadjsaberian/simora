package apikey

import (
	apikeyv1 "simora/contract/proto/user/v1/apikey"

	apikeyapp "simora/internal/user/application/apikey"
)

type Handler struct {
	apikeyv1.UnimplementedAPIKeyServiceServer

	apiKeyUC *apikeyapp.Service
}

func NewHandler(
	apiKeyUC *apikeyapp.Service,
) *Handler {
	return &Handler{
		apiKeyUC: apiKeyUC,
	}
}
