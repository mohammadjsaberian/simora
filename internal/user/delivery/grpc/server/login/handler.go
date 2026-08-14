package login

import (
	loginv1 "simora/contract/proto/user/v1/login"

	loginapp "simora/internal/user/application/login"
)

type Handler struct {
	loginv1.UnimplementedLoginServiceServer

	loginUC *loginapp.Service
}

func NewHandler(
	loginUC *loginapp.Service,
) *Handler {
	return &Handler{
		loginUC: loginUC,
	}
}
