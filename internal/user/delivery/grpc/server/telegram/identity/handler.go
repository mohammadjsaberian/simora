package identity

import (
	telegramv1 "simora/contract/proto/telegram/v1/user"
	telegramauth "simora/internal/user/application/telegram/identity"
)

type Handler struct {
	telegramv1.UnimplementedTelegramIdentityServiceServer

	usecase *telegramauth.Service
}

func NewHandler(
	usecase *telegramauth.Service,
) *Handler {
	return &Handler{
		usecase: usecase,
	}
}
