package bootstrap

import (
	"github.com/labstack/echo/v4"

	panelhttp "simora/internal/panel/delivery/http"
)

func NewHTTPServer(
	c *Container,
) *echo.Echo {

	e := echo.New()

	panelhttp.UserRoutes(
		e,
		c.UserHandler,
	)

	return e
}
