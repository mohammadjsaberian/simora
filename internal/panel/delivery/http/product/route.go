package product

import (
	"github.com/labstack/echo/v4"

	"simora/internal/panel/delivery/http/responder"
)

func RegisterRoutes(group *echo.Group, handler *Handler) {
	products := group.Group("/products")
	products.POST("", responder.Wrap(handler.Create))
	products.GET("", responder.Wrap(handler.List))
	products.GET("/:id", responder.Wrap(handler.Get))
	products.PUT("/:id", responder.Wrap(handler.Update))
	products.DELETE("/:id", responder.Wrap(handler.Delete))
}
