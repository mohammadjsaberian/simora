package getme

import (
	getmev1 "simora/contract/proto/user/v1/getme"

	getmeapp "simora/internal/user/application/getme"
)

type Handler struct {
	getmev1.UnimplementedGetMeServiceServer

	getMeUC *getmeapp.Service
}

func NewHandler(
	getMeUC *getmeapp.Service,
) *Handler {
	return &Handler{
		getMeUC: getMeUC,
	}
}
