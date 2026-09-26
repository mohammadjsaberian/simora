package category

import (
	"github.com/labstack/echo/v4"

	"simora/internal/panel/delivery/http/responder"
)

func RegisterRoutes(group *echo.Group, handler *Handler) {
	categories := group.Group("/categories")
	categories.POST("", responder.Wrap(handler.Create))
	categories.GET("", responder.Wrap(handler.List))
	categories.GET("/:id", responder.Wrap(handler.Get))
	categories.PUT("/:id", responder.Wrap(handler.Update))
	categories.DELETE("/:id", responder.Wrap(handler.Delete))
}
