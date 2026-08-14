package register

import (
	registerv1 "simora/contract/proto/user/v1/register"

	registerapp "simora/internal/user/application/register"
)

type Handler struct {
	registerv1.UnimplementedRegisterServiceServer

	registerUC *registerapp.Service
}

func NewHandler(
	registerUC *registerapp.Service,
) *Handler {
	return &Handler{
		registerUC: registerUC,
	}
}
