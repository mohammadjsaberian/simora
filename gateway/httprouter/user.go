package httprouter

import "github.com/labstack/echo/v4"

func (s *Server) registerUserRoutes(v1 *echo.Group) {

	v1.Group("/users")

}
