package httprouter

import "github.com/labstack/echo/v4"

type Server struct {
	router *echo.Echo
}

func New() *Server {

	s := &Server{
		router: echo.New(),
	}

	s.SetRoutes()

	return s
}

func (s *Server) Echo() *echo.Echo {
	return s.router
}
