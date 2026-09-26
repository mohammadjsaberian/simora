package http

import (
	"simora/internal/panel/delivery/http/middleware"
	"simora/pkg/auth"
	"simora/pkg/middleware/http"

	"github.com/labstack/echo/v4"
	echoSwagger "github.com/swaggo/echo-swagger"

	businesshandler "simora/internal/panel/delivery/http/business"
	categoryhandler "simora/internal/panel/delivery/http/category"
	producthandler "simora/internal/panel/delivery/http/product"
	userhandler "simora/internal/panel/delivery/http/user"
)

func Routes(
	e *echo.Echo,
	userHandler *userhandler.Handler,
	productHandler *producthandler.Handler,
	categoryHandler *categoryhandler.Handler,
	businessHandler *businesshandler.Handler,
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
	producthandler.RegisterRoutes(panel, productHandler)
	categoryhandler.RegisterRoutes(panel, categoryHandler)
	businesshandler.RegisterRoutes(panel, businessHandler)
}
