package user

import (
	"github.com/labstack/echo/v4"

	"simora/internal/panel/delivery/http/responder"
)

func RegisterUserRoutes(
	g *echo.Group,
	handler *Handler,
) {

	user := g.Group("/users")

	user.POST(
		"/register",
		responder.Wrap(handler.Register),
	)

	user.POST(
		"/login",
		responder.Wrap(handler.Login),
	)

	user.GET(
		"/me",
		responder.Wrap(handler.GetMe),
	)

	user.POST(
		"/refresh",
		responder.Wrap(handler.Refresh),
	)
}

func RegisterAPIKeyRoutes(
	g *echo.Group,
	handler *Handler,
) {

	apiKeys := g.Group("/apikey")

	apiKeys.POST(
		"/create",
		responder.Wrap(
			handler.CreateAPIKey,
		),
	)

	apiKeys.GET(
		"/list",
		responder.Wrap(
			handler.ListAPIKeys,
		),
	)
	apiKeys.GET(
		"/get/:id",
		responder.Wrap(
			handler.GetAPIKey,
		),
	)

	apiKeys.PUT(
		"/update/:id",
		responder.Wrap(
			handler.UpdateAPIKey,
		),
	)

	apiKeys.POST(
		"/revoke/:id",
		responder.Wrap(
			handler.RevokeAPIKey,
		),
	)
}
