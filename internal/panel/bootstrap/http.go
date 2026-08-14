package bootstrap

import (
	"simora/pkg/auth"

	"github.com/labstack/echo/v4"

	panelhttp "simora/internal/panel/delivery/http"
)

func NewHTTPServer(
	c *Container,
	authService *auth.Service,
) *echo.Echo {

	e := echo.New()

	panelhttp.UserRoutes(
		e,
		c.UserHandler,
		authService,
	)

	return e
}
