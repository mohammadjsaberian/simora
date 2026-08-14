package http

import (
	"simora/internal/panel/delivery/http/middleware"
	"simora/pkg/auth"
	"simora/pkg/middleware/http"

	"github.com/labstack/echo/v4"
	echoSwagger "github.com/swaggo/echo-swagger"

	userhandler "simora/internal/panel/delivery/http/user"
)

func UserRoutes(
	e *echo.Echo,
	userHandler *userhandler.Handler,
	authService *auth.Service,
) {
	e.GET("/swagger/*", echoSwagger.WrapHandler)

	api := e.Group("/api")
	api.Use(http.ResponseTime())
	// This middleware only forwards credentials; user service performs authentication.
	api.Use(middleware.AuthContext(authService))

	v1 := api.Group("/v1")
	panel := v1.Group("/panel")

	userhandler.RegisterUserRoutes(panel, userHandler)
	userhandler.RegisterAPIKeyRoutes(panel, userHandler)
}
