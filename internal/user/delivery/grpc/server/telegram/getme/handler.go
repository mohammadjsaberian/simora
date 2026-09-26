package getme

import (
	telegramv1 "simora/contract/proto/telegram/v1/user"

	getmeuc "simora/internal/user/application/telegram/getme"
)

type Handler struct {
	telegramv1.UnimplementedTelegramGetMeServiceServer

	usecase *getmeuc.Service
}

func New(
	usecase *getmeuc.Service,
) *Handler {
	return &Handler{
		usecase: usecase,
	}
}
