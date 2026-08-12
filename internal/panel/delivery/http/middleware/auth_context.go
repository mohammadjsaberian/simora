package middleware

import (
	usergrpc "simora/internal/panel/delivery/grpc/client/user"

	"github.com/labstack/echo/v4"
)

func AuthContext() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			ctx := usergrpc.AttachAuthorization(
				c.Request().Context(),
				c.Request().Header.Get("Authorization"),
			)

			c.SetRequest(c.Request().WithContext(ctx))

			return next(c)
		}
	}
}
