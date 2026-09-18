package business

import (
	"github.com/labstack/echo/v4"

	"simora/internal/panel/delivery/http/responder"
)

func RegisterRoutes(group *echo.Group, handler *Handler) {
	business := group.Group("/business")
	business.GET("/profile", responder.Wrap(handler.GetProfile))
	business.PUT("/setup", responder.Wrap(handler.CompleteSetup))
}
