package server

import (
	"simora/internal/user/delivery/grpc/server/apikey"
	"simora/internal/user/delivery/grpc/server/getme"
	"simora/internal/user/delivery/grpc/server/login"
	"simora/internal/user/delivery/grpc/server/refresh"
	"simora/internal/user/delivery/grpc/server/register"
	telegramgetme "simora/internal/user/delivery/grpc/server/telegram/getme"
	telegramidentity "simora/internal/user/delivery/grpc/server/telegram/identity"
)

type Server struct {
	Register         *register.Handler
	Login            *login.Handler
	GetMe            *getme.Handler
	Refresh          *refresh.Handler
	APIKey           *apikey.Handler
	TelegramIdentity *telegramidentity.Handler
	TelegramGetMe    *telegramgetme.Handler
}

func New(
	registerHandler *register.Handler,
	loginHandler *login.Handler,
	getMeHandler *getme.Handler,
	refreshHandler *refresh.Handler,
	apiKeyHandler *apikey.Handler,
	telegramIdentityHandler *telegramidentity.Handler,
	telegramGetMeHandler *telegramgetme.Handler,
) *Server {
	return &Server{
		Register:         registerHandler,
		Login:            loginHandler,
		GetMe:            getMeHandler,
		Refresh:          refreshHandler,
		APIKey:           apiKeyHandler,
		TelegramIdentity: telegramIdentityHandler,
		TelegramGetMe:    telegramGetMeHandler,
	}
}
